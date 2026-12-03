package cluster

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// The server signs in as ServerUser, a role of its own that owns the
// server's database and what is in it, and is no superuser: what runs as
// the server's role cannot run programs on the machine (COPY ... PROGRAM),
// nor read or write its files (pg_read_file, COPY ... TO a file), which
// PostgreSQL leaves to superusers. The superuser, User, signs in for the
// cluster's upkeep alone, as the cluster starts. ServerUser's password is
// made at each start of the app and kept in memory: no file holds it.

// serverRole makes ServerUser on conn, the superuser's, or sets it back to
// what it is: a role that signs in with the password of this start, and
// that is no superuser, makes neither databases nor roles, and neither
// replicates nor bypasses row security. The password is sent as its SCRAM
// verifier, which a statement written to the cluster's log does not give
// away.
func (c *Cluster) serverRole(ctx context.Context, conn *pgx.Conn) error {
	verifier, err := scramVerifier(c.serverPassword)
	if err != nil {
		return err
	}
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)", ServerUser).Scan(&exists); err != nil {
		return err
	}
	statement := "ALTER ROLE "
	if !exists {
		statement = "CREATE ROLE "
	}
	// The verifier holds base64 and the characters $ and : alone.
	_, err = conn.Exec(ctx, statement+pgx.Identifier{ServerUser}.Sanitize()+
		" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '"+verifier+"'")
	return err
}

// handOverQuery lists the statements that give $2 the database and what $1
// owns in it outside PostgreSQL's own schemas: its schemas, tables, views,
// sequences, functions, types and extended statistics, those of
// extensions left to them, and a column's sequence to its table; and its
// large objects. Extensions stay $1's: PostgreSQL gives them no other
// owner.
const handOverQuery = `
	WITH owner AS (SELECT oid FROM pg_roles WHERE rolname = $1)
	SELECT format('ALTER DATABASE %I OWNER TO %I', d.datname, $2::text)
	FROM pg_database d
	WHERE d.datname = current_database() AND d.datdba = (SELECT oid FROM owner)
	UNION ALL
	SELECT format('ALTER SCHEMA %I OWNER TO %I', n.nspname, $2::text)
	FROM pg_namespace n
	WHERE n.nspowner = (SELECT oid FROM owner) AND n.nspname NOT LIKE 'pg\_%' AND n.nspname <> 'information_schema'
		AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.classid = 'pg_namespace'::regclass AND d.objid = n.oid AND d.deptype = 'e')
	UNION ALL
	SELECT format('ALTER %s %s OWNER TO %I', CASE c.relkind WHEN 'v' THEN 'VIEW' WHEN 'm' THEN 'MATERIALIZED VIEW'
		WHEN 'S' THEN 'SEQUENCE' WHEN 'f' THEN 'FOREIGN TABLE' ELSE 'TABLE' END, c.oid::regclass, $2::text)
	FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
	WHERE c.relowner = (SELECT oid FROM owner) AND c.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
		AND n.nspname NOT LIKE 'pg\_%' AND n.nspname <> 'information_schema'
		AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.classid = 'pg_class'::regclass AND d.objid = c.oid AND d.deptype = 'e')
		AND NOT EXISTS (SELECT FROM pg_depend d WHERE c.relkind = 'S' AND d.classid = 'pg_class'::regclass AND d.objid = c.oid
			AND d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a', 'i'))
	UNION ALL
	SELECT format('ALTER ROUTINE %s OWNER TO %I', p.oid::regprocedure, $2::text)
	FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
	WHERE p.proowner = (SELECT oid FROM owner) AND n.nspname NOT LIKE 'pg\_%' AND n.nspname <> 'information_schema'
		AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.classid = 'pg_proc'::regclass AND d.objid = p.oid AND d.deptype = 'e')
	UNION ALL
	SELECT format('ALTER %s %s OWNER TO %I', CASE t.typtype WHEN 'd' THEN 'DOMAIN' ELSE 'TYPE' END, t.oid::regtype, $2::text)
	FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
	WHERE t.typowner = (SELECT oid FROM owner) AND n.nspname NOT LIKE 'pg\_%' AND n.nspname <> 'information_schema'
		AND (t.typtype IN ('e', 'd', 'r') OR (t.typtype = 'c' AND (SELECT relkind FROM pg_class WHERE oid = t.typrelid) = 'c'))
		AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.classid = 'pg_type'::regclass AND d.objid = t.oid AND d.deptype = 'e')
	UNION ALL
	SELECT format('ALTER STATISTICS %I.%I OWNER TO %I', n.nspname, s.stxname, $2::text)
	FROM pg_statistic_ext s JOIN pg_namespace n ON n.oid = s.stxnamespace
	WHERE s.stxowner = (SELECT oid FROM owner) AND n.nspname NOT LIKE 'pg\_%' AND n.nspname <> 'information_schema'
		AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.classid = 'pg_statistic_ext'::regclass AND d.objid = s.oid AND d.deptype = 'e')
	UNION ALL
	SELECT format('ALTER LARGE OBJECT %s OWNER TO %I', l.oid, $2::text)
	FROM pg_largeobject_metadata l
	WHERE l.lomowner = (SELECT oid FROM owner)`

// handOver gives ServerUser the server's database and what the superuser
// owns in it, in one transaction: a cluster made before the server had a
// role of its own holds the server's tables as the superuser's. Once
// handed over, a start finds nothing more to give, in one query.
func (c *Cluster) handOver(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	conn, err := c.connect(ctx, Database)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		rows, _ := tx.Query(ctx, handOverQuery, User, ServerUser)
		statements, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if len(statements) > 0 {
			c.logger().Info("Giving the database to its own role", "role", ServerUser, "objects", len(statements))
		}
		for _, statement := range statements {
			if _, err := tx.Exec(ctx, statement); err != nil {
				return err
			}
		}
		return nil
	})
}

// scramIterations is the iteration count of the verifiers PostgreSQL makes
// itself (scram_iterations).
const scramIterations = 4096

// scramVerifier is the SCRAM-SHA-256 verifier PostgreSQL keeps for
// password (RFC 5802 and RFC 7677), with a random salt.
func scramVerifier(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	salted, err := pbkdf2.Key(sha256.New, password, salt, scramIterations, sha256.Size)
	if err != nil {
		return "", err
	}
	key := func(name string) []byte {
		mac := hmac.New(sha256.New, salted)
		mac.Write([]byte(name))
		return mac.Sum(nil)
	}
	stored := sha256.Sum256(key("Client Key"))
	b64 := base64.StdEncoding.EncodeToString
	return "SCRAM-SHA-256$" + strconv.Itoa(scramIterations) + ":" + b64(salt) + "$" + b64(stored[:]) + ":" + b64(key("Server Key")), nil
}

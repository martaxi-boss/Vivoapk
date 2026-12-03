package config

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/moodiness/polyfin/internal/desktop"
	"github.com/moodiness/polyfin/internal/desktop/tools"
)

// prefix starts the names of Polyfin's environment variables.
const prefix = "POLYFIN_"

// Variable is one of the POLYFIN_ environment variables, as the admin app
// shows them: never a secret.
type Variable struct {
	Name string
	// Value is the value in effect, redacted: the one the environment
	// sets, or the default. Hidden values are empty.
	Value string
	// Set tells whether the environment sets the variable; Value is the
	// default otherwise.
	Set bool
	// Hidden marks a value not shown, as its name tells it holds a
	// password, a token or a key.
	Hidden bool
	// Known is false for a variable Polyfin does not read.
	Known bool
}

// Variables describes the POLYFIN_ variables environ sets, in os.Environ's
// form, and those cfg, loaded from them, gives a default, by name. The
// database URL shows its host and database only; the values of variables
// named after a password, a token, a key or a secret are hidden, and the
// addresses of the others keep their host only. The variables copied into
// the settings once (see Config.Environment) are not known: Polyfin no
// longer reads them.
func Variables(environ []string, cfg Config) []Variable {
	set := map[string]string{}
	for _, entry := range environ {
		name, value, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, prefix) {
			set[name] = value
		}
	}
	effective := map[string]string{
		"POLYFIN_DATABASE_URL":        databaseLocation(cfg.DatabaseURL),
		"POLYFIN_DATABASE":            embedded(cfg.Embedded),
		"POLYFIN_LISTEN":              cfg.Listen,
		"POLYFIN_DISCOVERY_PORT":      strconv.Itoa(cfg.DiscoveryPort),
		"POLYFIN_DLNA_PORT":           strconv.Itoa(cfg.DLNAPort),
		"POLYFIN_HDHOMERUN_PORT":      strconv.Itoa(cfg.HDHomeRunPort),
		"POLYFIN_HDHOMERUN_ADDRESSES": strings.Join(cfg.HDHomeRunAddresses, ","),
		"POLYFIN_FFPROBE":             cfg.FFprobe,
		"POLYFIN_FFMPEG":              cfg.FFmpeg,
		"POLYFIN_TESSERACT":           cfg.Tesseract,
		"POLYFIN_TESSDATA_DIR":        cfg.TessdataDir,
		"POLYFIN_TESSDATA_URL":        cfg.TessdataURL,
		"POLYFIN_DATA_DIR":            cfg.DataDir,
		"POLYFIN_FONTS_DIR":           cfg.FontsDir,
		"POLYFIN_WEB_DIR":             cfg.WebDir,
		"POLYFIN_ACME_DIRECTORY":      cfg.ACMEDirectory,
		"POLYFIN_ACME_CA_FILE":        cfg.ACMECAFile,
		"POLYFIN_LOG_LEVEL":           strings.ToLower(cfg.LogLevel.String()),
		// A secret, never shown: secretName hides it.
		"POLYFIN_SECRET_KEY": "",
	}
	// Polyfin Desktop's own, listed when it runs Polyfin only.
	if cfg.Desktop {
		effective[desktop.ServerVariable] = "1"
	}
	// The FFmpeg for older NVIDIA drivers of a test, read when set only.
	if value, ok := set[tools.OlderDriverVariable]; ok {
		effective[tools.OlderDriverVariable] = value
	}
	names := make([]string, 0, len(effective)+len(set))
	for name := range effective {
		names = append(names, name)
	}
	for name := range set {
		if _, known := effective[name]; !known {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	variables := make([]Variable, 0, len(names))
	for _, name := range names {
		raw, isSet := set[name]
		value, known := effective[name]
		v := Variable{Name: name, Set: isSet, Known: known}
		switch {
		case secretName(name):
			v.Hidden = true
		case name == "POLYFIN_DATABASE_URL":
			v.Value = value
		case known:
			v.Value = redactAddress(value)
		default:
			v.Value = redactAddress(raw)
		}
		variables = append(variables, v)
	}
	return variables
}

// embedded is the value of POLYFIN_DATABASE that gives on.
func embedded(on bool) string {
	if on {
		return EmbeddedDatabase
	}
	return ""
}

// secretName reports whether a variable's name tells its value is secret.
func secretName(name string) bool {
	name = strings.ToUpper(name)
	for _, word := range []string{"PASSWORD", "PASSWD", "TOKEN", "KEY", "SECRET", "CREDENTIAL"} {
		if strings.Contains(name, word) {
			return true
		}
	}
	return false
}

// Credentials returns the names of the variables environ sets, in
// os.Environ's form, that hold a credential of Polyfin's: the database
// URL, with its password, and the POLYFIN_ variables named after a
// password, a token, a key or a secret, POLYFIN_SECRET_KEY above all.
// Polyfin takes them out of its environment once it has read them, so
// that the programs it runs inherit none. The names are compared whatever
// their case, which Windows does not tell apart.
func Credentials(environ []string) []string {
	var names []string
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		upper := strings.ToUpper(name)
		if upper == "POLYFIN_DATABASE_URL" || strings.HasPrefix(upper, prefix) && secretName(upper) {
			names = append(names, name)
		}
	}
	return names
}

// databaseLocation is the host and database of a PostgreSQL connection
// string, a URL or keyword=value pairs, without its user and password.
func databaseLocation(connection string) string {
	if strings.Contains(connection, "://") {
		parsed, err := url.Parse(connection)
		if err != nil {
			return ""
		}
		return parsed.Host + "/" + strings.TrimPrefix(parsed.Path, "/")
	}
	var host, port, database string
	for field := range strings.FieldsSeq(connection) {
		key, value, _ := strings.Cut(field, "=")
		value = strings.Trim(value, "'")
		switch key {
		case "host":
			host = value
		case "port":
			port = value
		case "dbname":
			database = value
		}
	}
	if port != "" {
		host += ":" + port
	}
	return host + "/" + database
}

// redactAddress keeps the scheme and host of a value that is a URL, which
// may carry credentials in its other parts; other values are kept.
func redactAddress(value string) string {
	if !strings.Contains(value, "://") {
		return value
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" {
		return "…"
	}
	if parsed.User == nil && (parsed.Path == "" || parsed.Path == "/") && parsed.RawQuery == "" {
		return parsed.Scheme + "://" + parsed.Host
	}
	return parsed.Scheme + "://" + parsed.Host + "/…"
}

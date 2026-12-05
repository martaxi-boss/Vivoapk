// Package activity keeps the server's activity log, as Jellyfin's: who
// signed in or failed to, what was played, and the changes administrators
// made to users, settings and addons. Each entry keeps the phrase that
// names it with the words it names, so that it is read in the reader's
// language, and its name in the server language, as Jellyfin names them.
// Entries are kept Retention.
package activity

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/i18n"
)

// Retention is how long entries are kept.
const Retention = 30 * 24 * time.Hour

// SweepInterval is how often entries older than Retention are deleted.
const SweepInterval = 24 * time.Hour

// Severities, as Jellyfin's LogLevel names.
const (
	Information = "Information"
	Warning     = "Warning"
	Error       = "Error"
)

// Entry is one thing that happened.
type Entry struct {
	ID            int64
	Name          string
	Overview      *string
	ShortOverview *string
	// Type is the kind of entry, as Jellyfin's activity types where it has
	// one.
	Type   string
	ItemID *string
	// TitleStart and TitleEnd are where Name names the item, in
	// characters from its start: the title of a playback or a share link,
	// which the admin app links. Both are nil for the other entries, those
	// written before, and a name clipped.
	TitleStart *int
	TitleEnd   *int
	// UserID is the user the entry is about, nil when none is.
	UserID   *accounts.ID
	Date     time.Time
	Severity string
	// name and shortOverview are the phrases Name and ShortOverview are
	// written from, in the language of each reader.
	name, shortOverview *phrase
}

// Store records and lists entries.
type Store struct {
	db       *pgxpool.Pool
	settings func() accounts.Settings
	logger   *slog.Logger
	now      func() time.Time
	total    total
}

// total is how many entries the log holds, kept from the first count on,
// with each entry recorded and each sweep, so that listing all the
// entries counts them no more: known tells whether n holds. mu is held
// across the write and the count, which thus never interleave.
type total struct {
	mu    sync.Mutex
	known bool
	n     int
}

// New returns a store; settings gives the server language, which the
// name written with each entry is in, as are the entries read in no
// language of their own.
func New(db *pgxpool.Pool, settings func() accounts.Settings, logger *slog.Logger) *Store {
	return &Store{db: db, settings: settings, logger: logger, now: time.Now}
}

// record writes an entry, named from its phrases in the server language.
// The activity log is a record, not part of what is being done: a failure
// is logged, never returned.
func (s *Store) record(ctx context.Context, e Entry) {
	if s == nil {
		return
	}
	if e.Severity == "" {
		e.Severity = Information
	}
	language := s.settings().Language
	e.Name, e.TitleStart, e.TitleEnd, _ = e.name.in(language)
	if e.shortOverview != nil {
		short, _, _, _ := e.shortOverview.in(language)
		e.ShortOverview = &short
	}
	s.total.mu.Lock()
	defer s.total.mu.Unlock()
	_, err := s.db.Exec(context.WithoutCancel(ctx), `INSERT INTO activity_log (name, overview, short_overview, type, item_id, title_start, title_end, user_id, date, severity,
			name_phrase, short_overview_phrase)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		e.Name, clipped(e.Overview, 4096), e.ShortOverview, e.Type, e.ItemID, e.TitleStart, e.TitleEnd, e.UserID, s.now(), e.Severity,
		e.name, e.shortOverview)
	if err != nil {
		// Whether the entry was written is not known for sure: the next
		// listing counts them again.
		s.total.known = false
		s.logger.Warn("An activity could not be recorded", "type", e.Type, "error", err)
		return
	}
	s.total.n++
}

// maxName is the most characters a name, a short overview and each word of
// their phrases keep.
const maxName = 1024

func clip(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}

func clipped(s *string, n int) *string {
	if s == nil {
		return nil
	}
	return new(clip(*s, n))
}

// Query selects entries, as Jellyfin's activity log query does.
type Query struct {
	Start int
	// Limit is how many entries to return; 0 returns all.
	Limit int
	// MinDate keeps entries from that date; the zero time keeps all.
	MinDate time.Time
	// HasUserID keeps the entries about a user when true, the others when
	// false; nil keeps both.
	HasUserID *bool
	// Types and Severities keep the entries of these types and severities;
	// empty keeps all. Jellyfin's query has neither: the admin app uses
	// them.
	Types      []string
	Severities []string
	// Language is the language the entries are named in, one of
	// i18n.Languages; empty names them in the server language. Entries
	// written before their phrases were kept keep the name they were
	// written with.
	Language string
}

// Page is the entries a query selected, newest first, with how many it
// selects in all.
type Page struct {
	Entries []Entry
	Total   int
}

// Entries lists the entries q selects; a nil store has none.
func (s *Store) Entries(ctx context.Context, q Query) (Page, error) {
	if s == nil {
		return Page{Entries: []Entry{}}, nil
	}
	var minDate *time.Time
	if !q.MinDate.IsZero() {
		minDate = &q.MinDate
	}
	var limit *int
	if q.Limit > 0 {
		limit = &q.Limit
	}
	var types, severities []string
	if len(q.Types) > 0 {
		types = q.Types
	}
	if len(q.Severities) > 0 {
		severities = q.Severities
	}
	const where = `WHERE ($1::timestamptz IS NULL OR date >= $1) AND ($2::boolean IS NULL OR (user_id IS NOT NULL) = $2)
		AND ($3::text[] IS NULL OR type = ANY($3)) AND ($4::text[] IS NULL OR severity = ANY($4))`
	rows, err := s.db.Query(ctx, `SELECT id, name, overview, short_overview, type, item_id, title_start, title_end, user_id, date, severity,
			name_phrase, short_overview_phrase
		FROM activity_log `+where+` ORDER BY date DESC, id DESC OFFSET $5 LIMIT $6`, minDate, q.HasUserID, types, severities, max(q.Start, 0), limit)
	if err != nil {
		return Page{}, err
	}
	language := cmp.Or(q.Language, s.settings().Language)
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Entry, error) {
		var e Entry
		err := row.Scan(&e.ID, &e.Name, &e.Overview, &e.ShortOverview, &e.Type, &e.ItemID, &e.TitleStart, &e.TitleEnd, &e.UserID, &e.Date, &e.Severity,
			&e.name, &e.shortOverview)
		e.read(language)
		return e, err
	})
	if err != nil {
		return Page{}, err
	}
	page := Page{Entries: append([]Entry{}, entries...)}
	if minDate == nil && q.HasUserID == nil && types == nil && severities == nil {
		page.Total, err = s.count(ctx)
		return page, err
	}
	err = s.db.QueryRow(ctx, "SELECT count(*) FROM activity_log "+where, minDate, q.HasUserID, types, severities).Scan(&page.Total)
	return page, err
}

// count tells how many entries the log holds, counting them only the
// first time, or after a write that may or may not have happened.
func (s *Store) count(ctx context.Context) (int, error) {
	s.total.mu.Lock()
	defer s.total.mu.Unlock()
	if !s.total.known {
		if err := s.db.QueryRow(ctx, "SELECT count(*) FROM activity_log").Scan(&s.total.n); err != nil {
			return 0, err
		}
		s.total.known = true
	}
	return s.total.n, nil
}

// Sweep deletes the entries older than Retention and returns how many.
func (s *Store) Sweep(ctx context.Context) (int64, error) {
	s.total.mu.Lock()
	defer s.total.mu.Unlock()
	tag, err := s.db.Exec(ctx, "DELETE FROM activity_log WHERE date < $1", s.now().Add(-Retention))
	if err != nil {
		s.total.known = false
	}
	s.total.n -= int(tag.RowsAffected())
	return tag.RowsAffected(), err
}

// phrase is a text of an entry, its name or its short overview, as the key
// of its text in phrases and the words that fill it, kept in the log as
// JSON so that the entry is named in each reader's language. Title, when
// set, is the index of the argument that is the title of the entry's
// item, which the admin app links.
type phrase struct {
	Key   string `json:"key"`
	Args  []arg  `json:"args,omitempty"`
	Title *int   `json:"title,omitempty"`
}

// arg is what fills a phrase: words as written, such as a user's name or a
// title; a number; another phrase, by its key in phrases, such as the name
// of a section or a secret; or a list of them, separated by commas.
type arg struct {
	Text   *string `json:"text,omitempty"`
	Number *int    `json:"number,omitempty"`
	Phrase string  `json:"phrase,omitempty"`
	List   []arg   `json:"list,omitempty"`
}

// say is the phrase of key in phrases, filled with args.
func say(key string, args ...arg) *phrase {
	return &phrase{Key: key, Args: args}
}

// sayTitled is the phrase of key in phrases, filled with args, of which
// args[title] is the title of the entry's item.
func sayTitled(key string, title int, args ...arg) *phrase {
	return &phrase{Key: key, Args: args, Title: &title}
}

// words are text as written, clipped to maxName characters.
func words(text string) arg {
	return arg{Text: new(clip(text, maxName))}
}

func number(n int) arg {
	return arg{Number: &n}
}

// named is the phrase of key in phrases, as an argument, or text as
// written when phrases does not hold key.
func named(key, text string) arg {
	if _, ok := phrases[key]; !ok {
		return words(text)
	}
	return arg{Phrase: key}
}

// titleMark stands for the title in a name formatted again, to find where
// the title lies.
const titleMark = "\x00"

// in names p in language and tells where the name holds the title, in
// characters: a template may place it anywhere, so the name is formatted
// again with a mark in its place. Neither is set for an empty title nor a
// name clipped to maxName characters. ok is false for a key phrases does
// not hold, that of a later version of Polyfin.
func (p *phrase) in(language string) (name string, start, end *int, ok bool) {
	text, ok := phrases[p.Key]
	if !ok {
		return "", nil, nil, false
	}
	format := text.In(language)
	values := make([]any, len(p.Args))
	for i, a := range p.Args {
		values[i] = a.in(language)
	}
	name = fmt.Sprintf(format, values...)
	if utf8.RuneCountInString(name) > maxName {
		return clip(name, maxName), nil, nil, true
	}
	if p.Title == nil || *p.Title < 0 || *p.Title >= len(values) {
		return name, nil, nil, true
	}
	title, _ := values[*p.Title].(string)
	if title == "" {
		return name, nil, nil, true
	}
	values[*p.Title] = titleMark
	before, _, found := strings.Cut(fmt.Sprintf(format, values...), titleMark)
	if !found {
		return name, nil, nil, true
	}
	from := utf8.RuneCountInString(before)
	return name, &from, new(from + utf8.RuneCountInString(title)), true
}

// in is a in language, a string or a number.
func (a arg) in(language string) any {
	switch {
	case a.Text != nil:
		return *a.Text
	case a.Number != nil:
		return *a.Number
	case a.Phrase != "":
		if text, ok := phrases[a.Phrase]; ok {
			return text.In(language)
		}
		return a.Phrase
	}
	names := make([]string, len(a.List))
	for i, item := range a.List {
		names[i] = fmt.Sprint(item.in(language))
	}
	return strings.Join(names, ", ")
}

// read names e in language from its phrases, when it was written with
// phrases this version of Polyfin knows; else e keeps the name and short
// overview it was written with, in the server language of the time.
func (e *Entry) read(language string) {
	if e.name != nil {
		if name, start, end, ok := e.name.in(language); ok {
			e.Name, e.TitleStart, e.TitleEnd = name, start, end
		}
	}
	if e.shortOverview != nil {
		if short, _, _, ok := e.shortOverview.in(language); ok {
			e.ShortOverview = &short
		}
	}
}

// phrases are the texts entries are named with, in each language, with %s
// and %d for their arguments, by the key each entry keeps for Retention: a
// key, once released, is never renamed nor given another meaning.
var phrases = map[string]i18n.Text{
	"address": {"Address: %s", "Adresse\u202f: %s", "Adresse: %s", "Dirección: %s", "Indirizzo: %s", "Endereço: %s"},
	"version": {"Version %s", "Version %s", "Version %s", "Versión %s", "Versione %s", "Versão %s"},

	// Sign-ins. The phrases without a device name the entries written
	// before 0.96.0, and the failed sign-ins of no known app.
	"signedIn":     {"%s signed in", "Connexion de %s", "%s hat sich angemeldet", "%s ha iniciado sesión", "%s ha effettuato l’accesso", "%s entrou"},
	"signInFailed": {"Failed sign-in as %s", "Échec de connexion en tant que %s", "Fehlgeschlagene Anmeldung als %s", "Inicio de sesión fallido como %s", "Accesso non riuscito come %s", "Falha no login como %s"},
	"signedInFrom": {"%s signed in from %s", "Connexion de %s depuis %s", "%s hat sich von %s aus angemeldet", "%s ha iniciado sesión desde %s", "%s ha effettuato l’accesso con %s", "%s entrou usando %s"},
	"signInFailedFrom": {
		"Failed sign-in as %s from %s",
		"Échec de connexion en tant que %s depuis %s",
		"Fehlgeschlagene Anmeldung als %s von %s aus",
		"Inicio de sesión fallido como %s desde %s",
		"Accesso non riuscito come %s con %s",
		"Falha no login como %s usando %s",
	},
	"signInRefusedRemote": {
		"%s may not sign in from outside the local network",
		"%s ne peut pas se connecter depuis l’extérieur du réseau local",
		"%s darf sich nicht von außerhalb des lokalen Netzwerks anmelden",
		"%s no puede iniciar sesión desde fuera de la red local",
		"%s non può accedere dall’esterno della rete locale",
		"%s não pode entrar de fora da rede local",
	},
	"recoveryCodeUsed": {"%s signed in with a recovery code", "%s s’est connecté avec un code de secours", "%s hat sich mit einem Wiederherstellungscode angemeldet", "%s ha iniciado sesión con un código de recuperación", "%s ha effettuato l’accesso con un codice di recupero", "%s entrou com um código de recuperação"},

	// The apps a device phrase names by a phrase (see on), after a
	// preposition, as German declines them, then in a list of devices.
	"app.admin":         {"the admin app", "l’appli d’administration", "der Admin-App", "la aplicación de administración", "l’applicazione di amministrazione", "o aplicativo de administração"},
	"app.unnamed":       {"an unnamed app", "une appli sans nom", "einer unbenannten App", "una aplicación sin nombre", "un’applicazione senza nome", "um aplicativo sem nome"},
	"app.unnamedListed": {"an unnamed app", "une appli sans nom", "eine unbenannte App", "una aplicación sin nombre", "un’applicazione senza nome", "um aplicativo sem nome"},

	// Apps back online, and sign-outs: a device's, then an account's from
	// all of its devices, which the short overview lists.
	"backOnline": {"%s is back online on %s", "%s est de retour en ligne sur %s", "%s ist auf %s wieder online", "%s vuelve a estar en línea en %s", "%s è di nuovo online su %s", "%s está online de novo em %s"},
	"signedOut":  {"%s signed out of %s", "Déconnexion de %s sur %s", "%s hat sich auf %s abgemeldet", "%s ha cerrado sesión en %s", "%s si è disconnesso da %s", "%s saiu da conta em %s"},
	"signedOutBy": {
		"%s signed %s out of %s",
		"%s a déconnecté %s sur %s",
		"%s hat %s auf %s abgemeldet",
		"%s ha cerrado la sesión de %s en %s",
		"%s ha disconnesso %s da %s",
		"%s desconectou %s em %s",
	},
	"signedOutByAdministrator": {
		"%s was signed out of %s by an administrator",
		"%s a été déconnecté sur %s par un administrateur",
		"%s wurde auf %s von einem Administrator abgemeldet",
		"Un administrador ha cerrado la sesión de %s en %s",
		"%s è stato disconnesso da %s da un amministratore",
		"%s foi desconectado em %s por um administrador",
	},
	"signedOutUnused": {
		"%s was signed out of %s, unused for %d days",
		"%s a été déconnecté sur %s, inutilisé depuis %d jours",
		"%s wurde auf %s abgemeldet, seit %d Tagen ungenutzt",
		"Se ha cerrado la sesión de %s en %s, sin usar desde hace %d días",
		"%s è stato disconnesso da %s, inutilizzato da %d giorni",
		"%s foi desconectado em %s, sem uso há %d dias",
	},
	"signedOutUnusedDay": {
		"%s was signed out of %s, unused for a day",
		"%s a été déconnecté sur %s, inutilisé depuis un jour",
		"%s wurde auf %s abgemeldet, seit einem Tag ungenutzt",
		"Se ha cerrado la sesión de %s en %s, sin usar desde hace un día",
		"%s è stato disconnesso da %s, inutilizzato da un giorno",
		"%s foi desconectado em %s, sem uso há um dia",
	},
	"signedOutLimit": {
		"%s was signed out of %s, past the limit of %d devices",
		"%s a été déconnecté sur %s, au-delà de la limite de %d appareils",
		"%s wurde auf %s abgemeldet, über der Grenze von %d Geräten",
		"Se ha cerrado la sesión de %s en %s, por encima del límite de %d dispositivos",
		"%s è stato disconnesso da %s, oltre il limite di %d dispositivi",
		"%s foi desconectado em %s, além do limite de %d dispositivos",
	},
	"signedOutPassword": {
		"The new password of %s signed their devices out",
		"Le nouveau mot de passe de %s a déconnecté ses appareils",
		"Das neue Passwort von %s hat die Geräte abgemeldet",
		"La nueva contraseña de %s ha cerrado la sesión de sus dispositivos",
		"La nuova password di %s ha disconnesso i suoi dispositivi",
		"A nova senha de %s desconectou os dispositivos",
	},
	"signedOutDisabled": {
		"%s was disabled and signed out of their devices",
		"%s a été désactivé et déconnecté de ses appareils",
		"%s wurde deaktiviert und auf den Geräten abgemeldet",
		"Se ha desactivado a %s y se ha cerrado la sesión de sus dispositivos",
		"%s è stato disattivato e disconnesso dai suoi dispositivi",
		"%s foi desativado e desconectado dos dispositivos",
	},
	"devices": {"Devices: %s", "Appareils\u202f: %s", "Geräte: %s", "Dispositivos: %s", "Dispositivi: %s", "Dispositivos: %s"},

	// Playback.
	"videoStarted": {"%s is playing %s on %s", "%s regarde %s sur %s", "%s schaut %s auf %s", "%s está viendo %s en %s", "%s sta guardando %s su %s", "%s está assistindo %s em %s"},
	"videoStopped": {"%s stopped playing %s on %s", "%s a arrêté %s sur %s", "%s hat %s auf %s beendet", "%s ha dejado de ver %s en %s", "%s ha smesso di guardare %s su %s", "%s parou de assistir %s em %s"},
	"audioStarted": {"%s is playing %s on %s", "%s écoute %s sur %s", "%s hört %s auf %s", "%s está escuchando %s en %s", "%s sta ascoltando %s su %s", "%s está ouvindo %s em %s"},
	"audioStopped": {"%s has finished playing %s on %s", "%s a fini d’écouter %s sur %s", "%s hat %s auf %s fertig gehört", "%s ha terminado de escuchar %s en %s", "%s ha finito di ascoltare %s su %s", "%s terminou de ouvir %s em %s"},

	// Users.
	"userCreated":       {"User %s was created", "Utilisateur %s créé", "Benutzer %s wurde erstellt", "Se ha creado el usuario %s", "Utente %s creato", "Usuário %s criado"},
	"userJoined":        {"%s joined through an invite", "%s a rejoint le serveur grâce à une invitation", "%s ist über eine Einladung beigetreten", "%s se ha unido mediante una invitación", "%s ha aderito tramite un invito", "%s entrou por um convite"},
	"userJoinedThrough": {"%s joined through %s's invite", "%s a rejoint le serveur grâce à l’invitation de %s", "%s ist über die Einladung von %s beigetreten", "%s se ha unido mediante la invitación de %s", "%s ha aderito tramite l’invito di %s", "%s entrou pelo convite de %s"},
	"userDeleted":       {"User %s was deleted", "Utilisateur %s supprimé", "Benutzer %s wurde gelöscht", "Se ha borrado el usuario %s", "Utente %s eliminato", "Usuário %s excluído"},
	"userChanged":       {"User %s was changed", "Utilisateur %s modifié", "Benutzer %s wurde geändert", "Se ha modificado el usuario %s", "Utente %s modificato", "Usuário %s alterado"},
	"accountEnded":      {"The account of %s ended", "Le compte de %s a pris fin", "Das Konto von %s ist abgelaufen", "La cuenta de %s ha finalizado", "L’account di %s è scaduto", "A conta de %s foi encerrada"},
	"passwordChanged":   {"The password of %s was changed", "Mot de passe de %s changé", "Das Passwort von %s wurde geändert", "Se ha cambiado la contraseña de %s", "Password di %s modificata", "Senha de %s alterada"},
	"twoStepOn":         {"%s turned two-step sign-in on", "%s a activé la connexion en deux étapes", "%s hat die zweistufige Anmeldung aktiviert", "%s ha activado el inicio de sesión en dos pasos", "%s ha attivato l’accesso in due passaggi", "%s ativou o login em duas etapas"},
	"twoStepOff":        {"%s turned two-step sign-in off", "%s a désactivé la connexion en deux étapes", "%s hat die zweistufige Anmeldung deaktiviert", "%s ha desactivado el inicio de sesión en dos pasos", "%s ha disattivato l’accesso in due passaggi", "%s desativou o login em duas etapas"},
	"twoStepOffFor":     {"%s turned two-step sign-in off for %s", "%s a désactivé la connexion en deux étapes de %s", "%s hat die zweistufige Anmeldung für %s deaktiviert", "%s ha desactivado el inicio de sesión en dos pasos de %s", "%s ha disattivato l’accesso in due passaggi di %s", "%s desativou o login em duas etapas de %s"},
	"limitsReset":       {"%s reset the settings of %s to their defaults", "%s a rétabli les réglages par défaut de %s", "%s hat die Einstellungen von %s auf die Standardwerte zurückgesetzt", "%s ha restablecido los ajustes predeterminados de %s", "%s ha ripristinato le impostazioni predefinite di %s", "%s redefiniu as configurações de %s para o padrão"},

	// The sections of a group's page, by the names of
	// accounts.GroupChanges.Sections.
	"section." + accounts.SectionName:      {"Name", "Nom", "Name", "Nombre", "Nome", "Nome"},
	"section." + accounts.SectionAccess:    {"Access", "Accès", "Zugriff", "Acceso", "Accesso", "Acesso"},
	"section." + accounts.SectionPlayback:  {"Playback and access", "Lecture et accès", "Wiedergabe und Zugriff", "Reproducción y acceso", "Riproduzione e accesso", "Reprodução e acesso"},
	"section." + accounts.SectionParental:  {"Parental control", "Contrôle parental", "Kindersicherung", "Control parental", "Controllo parentale", "Controle parental"},
	"section." + accounts.SectionLibraries: {"Visible libraries", "Bibliothèques visibles", "Sichtbare Bibliotheken", "Bibliotecas visibles", "Librerie visibili", "Bibliotecas visíveis"},
	"section." + accounts.SectionGenres:    {"Blocked genres", "Genres bloqués", "Gesperrte Genres", "Géneros bloqueados", "Generi bloccati", "Gêneros bloqueados"},
	"section." + accounts.SectionHours:     {"Allowed hours", "Horaires autorisés", "Erlaubte Zeiten", "Horario permitido", "Orari consentiti", "Horários permitidos"},
	"section." + accounts.SectionChannels:  {"Live TV channels", "Chaînes de TV en direct", "Live-TV-Sender", "Canales de TV en directo", "Canali TV in diretta", "Canais de TV ao vivo"},

	// Groups.
	"groupCreated":            {"Group %s was created", "Groupe %s créé", "Gruppe %s wurde erstellt", "Se ha creado el grupo %s", "Gruppo %s creato", "Grupo %s criado"},
	"groupChanged":            {"Group %s was changed: %s", "Groupe %s modifié\u202f: %s", "Gruppe %s wurde geändert: %s", "Se ha modificado el grupo %s: %s", "Gruppo %s modificato: %s", "Grupo %s alterado: %s"},
	"groupDeleted":            {"Group %s was deleted", "Groupe %s supprimé", "Gruppe %s wurde gelöscht", "Se ha borrado el grupo %s", "Gruppo %s eliminato", "Grupo %s excluído"},
	"groupMemberAdded":        {"%s joined the group %s", "%s a rejoint le groupe %s", "%s ist der Gruppe %s beigetreten", "%s se ha unido al grupo %s", "%s fa ora parte del gruppo %s", "%s entrou no grupo %s"},
	"groupMemberRemoved":      {"%s left the group %s", "%s a quitté le groupe %s", "%s hat die Gruppe %s verlassen", "%s ha dejado el grupo %s", "%s ha lasciato il gruppo %s", "%s saiu do grupo %s"},
	"groupMemberDetached":     {"%s no longer follows the group %s for %s", "%s ne suit plus le groupe %s pour %s", "%s folgt der Gruppe %s nicht mehr für %s", "%s ya no sigue el grupo %s en %s", "%s non segue più il gruppo %s per %s", "%s não segue mais o grupo %s em %s"},
	"groupMemberDetachedFrom": {"%s no longer follows the group %s for %s: changed from %s", "%s ne suit plus le groupe %s pour %s\u202f: modifié depuis %s", "%s folgt der Gruppe %s nicht mehr für %s: geändert in %s", "%s ya no sigue el grupo %s en %s: cambiado desde %s", "%s non segue più il gruppo %s per %s: modificato da %s", "%s não segue mais o grupo %s em %s: alterado em %s"},
	"groupMemberFollows":      {"%s follows the group %s again for %s", "%s suit de nouveau le groupe %s pour %s", "%s folgt der Gruppe %s wieder für %s", "%s vuelve a seguir el grupo %s en %s", "%s segue di nuovo il gruppo %s per %s", "%s voltou a seguir o grupo %s em %s"},
	"groupReset":              {"%s reset the settings of the group %s to their defaults", "%s a rétabli les réglages par défaut du groupe %s", "%s hat die Einstellungen der Gruppe %s auf die Standardwerte zurückgesetzt", "%s ha restablecido los ajustes predeterminados del grupo %s", "%s ha ripristinato le impostazioni predefinite del gruppo %s", "%s redefiniu as configurações do grupo %s para o padrão"},

	// The server.
	"settingsSaved": {"%s saved the server settings", "%s a enregistré les paramètres du serveur", "%s hat die Servereinstellungen gespeichert", "%s ha guardado los ajustes del servidor", "%s ha salvato le impostazioni del server", "%s salvou as configurações do servidor"},
	"libraryOrderApplied": {"%s applied the order of the libraries to every user (%d with an order of their own)",
		"%s a appliqué l’ordre des bibliothèques à tous les utilisateurs (%d avec un ordre à eux)",
		"%s hat die Reihenfolge der Bibliotheken auf alle Benutzer angewendet (%d mit eigener Reihenfolge)",
		"%s ha aplicado el orden de las bibliotecas a todos los usuarios (%d con un orden propio)",
		"%s ha applicato l’ordine delle librerie a tutti gli utenti (%d con un ordine proprio)",
		"%s aplicou a ordem das bibliotecas a todos os usuários (%d com uma ordem própria)"},
	"metricsTokenMade":      {"%s made a new metrics token", "%s a créé un nouveau jeton des métriques", "%s hat ein neues Metrik-Token erstellt", "%s ha creado un nuevo token de métricas", "%s ha creato un nuovo token delle metriche", "%s criou um novo token de métricas"},
	"backupRestored":        {"%s restored the database backup %s", "%s a restauré la sauvegarde de la base de données %s", "%s hat das Datenbank-Backup %s wiederhergestellt", "%s ha restaurado la copia de seguridad de la base de datos %s", "%s ha ripristinato il backup del database %s", "%s restaurou o backup do banco de dados %s"},
	"backupRestoredAtSetup": {"The database backup %s was restored from the setup page", "La sauvegarde de la base de données %s a été restaurée depuis la page d’installation", "Das Datenbank-Backup %s wurde auf der Einrichtungsseite wiederhergestellt", "La copia de seguridad de la base de datos %s se ha restaurado desde la página de configuración", "Il backup del database %s è stato ripristinato dalla pagina di configurazione", "O backup do banco de dados %s foi restaurado na página de configuração"},
	"serverRestarted":       {"%s restarted Polyfin", "%s a redémarré Polyfin", "%s hat Polyfin neu gestartet", "%s ha reiniciado Polyfin", "%s ha riavviato Polyfin", "%s reiniciou o Polyfin"},
	"signingSecretReplaced": {"%s made a new signing secret and restarted Polyfin", "%s a créé un nouveau secret de signature et redémarré Polyfin", "%s hat ein neues Signaturgeheimnis erstellt und Polyfin neu gestartet", "%s ha creado un nuevo secreto de firma y ha reiniciado Polyfin", "%s ha creato un nuovo segreto di firma e riavviato Polyfin", "%s criou um novo segredo de assinatura e reiniciou o Polyfin"},
	"desktopUpdateStarted":  {"%s had Polyfin Desktop install Polyfin %s", "%s a fait installer Polyfin %s à Polyfin Desktop", "%s hat Polyfin Desktop Polyfin %s installieren lassen", "%s ha hecho que Polyfin Desktop instale Polyfin %s", "%s ha fatto installare Polyfin %s a Polyfin Desktop", "%s fez o Polyfin Desktop instalar o Polyfin %s"},
	"updateToolAsked":       {"%s asked the update tool to update now", "%s a demandé à l’outil de mise à jour de mettre à jour maintenant", "%s hat das Update-Werkzeug um ein sofortiges Update gebeten", "%s ha pedido a la herramienta de actualización que actualice ahora", "%s ha chiesto allo strumento di aggiornamento di aggiornare ora", "%s pediu à ferramenta de atualização que atualize agora"},

	// The secrets that can be revealed: the server's, by their admin API
	// name, and the users' own API keys, by service.
	"secretRevealed":           {"%s revealed %s", "%s a affiché %s", "%s hat %s angezeigt", "%s ha mostrado %s", "%s ha mostrato %s", "%s exibiu %s"},
	"secret.publicMetaDbKey":   {"the PublicMetaDB key", "la clé PublicMetaDB", "den PublicMetaDB-Schlüssel", "la clave de PublicMetaDB", "la chiave PublicMetaDB", "a chave do PublicMetaDB"},
	"secret.theIntroDbKey":     {"the TheIntroDB key", "la clé TheIntroDB", "den TheIntroDB-Schlüssel", "la clave de TheIntroDB", "la chiave TheIntroDB", "a chave do TheIntroDB"},
	"secret.mdblistRatingsKey": {"the MDBList API key for ratings", "la clé d’API MDBList des notes", "den MDBList-API-Schlüssel für Bewertungen", "la clave API de MDBList para las valoraciones", "la chiave API MDBList per i voti", "a chave da API do MDBList para avaliações"},
	"secret.tmdbKey":           {"the TMDB key", "la clé TMDB", "den TMDB-Schlüssel", "la clave de TMDB", "la chiave TMDB", "a chave do TMDB"},
	"secret.traktClientSecret": {"the Trakt client secret", "le client secret Trakt", "das Trakt-Client-Secret", "el secreto de cliente de Trakt", "il client secret di Trakt", "o segredo do cliente do Trakt"},
	"secret.lastFmSecret":      {"the Last.fm shared secret", "le secret partagé Last.fm", "das gemeinsame Last.fm-Secret", "el secreto compartido de Last.fm", "il segreto condiviso di Last.fm", "o segredo compartilhado do Last.fm"},
	"secret.mdblist":           {"their MDBList API key", "sa clé d’API MDBList", "den eigenen MDBList-API-Schlüssel", "su clave API de MDBList", "la propria chiave API MDBList", "a própria chave da API do MDBList"},
	"secret.publicmetadb":      {"their PublicMetaDB API key", "sa clé d’API PublicMetaDB", "den eigenen PublicMetaDB-API-Schlüssel", "su clave API de PublicMetaDB", "la propria chiave API PublicMetaDB", "a própria chave da API do PublicMetaDB"},
	"secret.listenbrainz":      {"their ListenBrainz user token", "son jeton d’utilisateur ListenBrainz", "das eigene ListenBrainz-Benutzertoken", "su token de usuario de ListenBrainz", "il proprio token utente ListenBrainz", "o próprio token de usuário do ListenBrainz"},
	"secret.metricsToken":      {"the metrics token", "le jeton des métriques", "das Metrik-Token", "el token de métricas", "il token delle metriche", "o token de métricas"},
	"secret.updateToolToken":   {"the update tool's token", "le jeton de l’outil de mise à jour", "das Token des Update-Werkzeugs", "el token de la herramienta de actualización", "il token dello strumento di aggiornamento", "o token da ferramenta de atualização"},

	// Addons.
	"addonInstalledOwn":    {"%s installed the addon %s for themselves", "%s a installé l’addon %s pour son compte", "%s hat das Add-on %s für sich installiert", "%s ha instalado la extensión %s para su cuenta", "%s ha installato l’add-on %s per il proprio account", "%s instalou o complemento %s para a própria conta"},
	"addonInstalledShared": {"%s installed the addon %s for the server", "%s a installé l’addon %s pour le serveur", "%s hat das Add-on %s für den Server installiert", "%s ha instalado la extensión %s para el servidor", "%s ha installato l’add-on %s per il server", "%s instalou o complemento %s para o servidor"},
	"addonRemovedOwn":      {"%s removed the addon %s for themselves", "%s a retiré l’addon %s pour son compte", "%s hat das Add-on %s für sich entfernt", "%s ha quitado la extensión %s de su cuenta", "%s ha rimosso l’add-on %s dal proprio account", "%s removeu o complemento %s da própria conta"},
	"addonRemovedShared":   {"%s removed the addon %s for the server", "%s a retiré l’addon %s pour le serveur", "%s hat das Add-on %s für den Server entfernt", "%s ha quitado la extensión %s del servidor", "%s ha rimosso l’add-on %s dal server", "%s removeu o complemento %s do servidor"},
	"addonRenamed":         {"%s renamed the addon %s to %s", "%s a renommé l’addon %s en %s", "%s hat das Add-on %s in %s umbenannt", "%s ha cambiado el nombre de la extensión %s a %s", "%s ha rinominato l’add-on %s in %s", "%s renomeou o complemento %s para %s"},
	"addonUsedByEveryone":  {"%s made the addon %s used by everyone", "%s a ouvert l’addon %s à tout le monde", "%s hat das Add-on %s für alle freigegeben", "%s ha hecho que todos usen la extensión %s", "%s ha reso l’add-on %s usato da tutti", "%s fez o complemento %s ser usado por todos"},
	"addonUsedByNoOne":     {"%s made the addon %s used by no one", "%s a retiré l’addon %s à tout le monde", "%s hat das Add-on %s für niemanden freigegeben", "%s ha hecho que nadie use la extensión %s", "%s ha reso l’add-on %s usato da nessuno", "%s fez o complemento %s não ser usado por ninguém"},
	"addonUsedBy":          {"%s limited the addon %s to %s", "%s a réservé l’addon %s à %s", "%s hat das Add-on %s auf %s beschränkt", "%s ha limitado la extensión %s a %s", "%s ha limitato l’add-on %s a %s", "%s limitou o complemento %s a %s"},

	// Recordings.
	"recordingScheduled": {"%s scheduled the recording of %s", "%s a programmé l’enregistrement de %s", "%s hat die Aufnahme von %s geplant", "%s ha programado la grabación de %s", "%s ha pianificato la registrazione di %s", "%s agendou a gravação de %s"},
	"recordingDeleted":   {"%s deleted the recording of %s", "%s a supprimé l’enregistrement de %s", "%s hat die Aufnahme von %s gelöscht", "%s ha borrado la grabación de %s", "%s ha eliminato la registrazione di %s", "%s excluiu a gravação de %s"},

	// Share links, each filled with its user's name, then its title.
	"shareLinkMade":    {"%s shared %s through a link", "%s a partagé %s par un lien", "%s hat %s per Link geteilt", "%s ha compartido %s mediante un enlace", "%s ha condiviso %s tramite un link", "%s compartilhou %s por um link"},
	"shareLinkRevoked": {"The link %s shared for %s was revoked", "Le lien partagé par %s pour %s a été révoqué", "Der Link, den %s für %s geteilt hat, wurde widerrufen", "Se ha revocado el enlace que %s compartió para %s", "Il link condiviso da %s per %s è stato revocato", "O link compartilhado por %s para %s foi revogado"},
	"shareLinkExpired": {"The link %s shared for %s expired", "Le lien partagé par %s pour %s a expiré", "Der Link, den %s für %s geteilt hat, ist abgelaufen", "Ha caducado el enlace que %s compartió para %s", "Il link condiviso da %s per %s è scaduto", "O link compartilhado por %s para %s expirou"},
	"revokedBy":        {"Revoked by %s", "Révoqué par %s", "Widerrufen von %s", "Revocado por %s", "Revocato da %s", "Revogado por %s"},
	"sharedPlayed":     {"A guest played %[2]s through the link shared by %[1]s", "Un invité a lu %[2]s grâce au lien partagé par %[1]s", "Ein Gast hat %[2]s über den von %[1]s geteilten Link abgespielt", "Un invitado ha reproducido %[2]s mediante el enlace compartido por %[1]s", "Un ospite ha riprodotto %[2]s tramite il link condiviso da %[1]s", "Um convidado reproduziu %[2]s pelo link compartilhado por %[1]s"},
}

// cameFrom is the short overview of an entry that came from address. The
// methods below record nothing on a nil store.
func cameFrom(address string) *phrase {
	return say("address", words(address))
}

// on names the device and app of info: the device, then its app in
// parentheses, either alone, or the admin app. ok is false when info
// names neither, and the argument names an unnamed app.
func on(info accounts.DeviceInfo) (device arg, ok bool) {
	switch {
	case info.Client == accounts.AdminApp:
		return arg{Phrase: "app.admin"}, true
	case info.DeviceName == "" && info.Client == "":
		return arg{Phrase: "app.unnamed"}, false
	case info.DeviceName == "":
		return words(info.Client), true
	case info.Client == "":
		return words(info.DeviceName), true
	}
	return words(info.DeviceName + " (" + info.Client + ")"), true
}

// SignedIn records that user signed in with info, the app and device of a
// Jellyfin app, or accounts.AdminApp, from its RemoteAddress.
func (s *Store) SignedIn(ctx context.Context, user accounts.User, info accounts.DeviceInfo) {
	name := say("signedIn", words(user.Name))
	if device, ok := on(info); ok {
		name = say("signedInFrom", words(user.Name), device)
	}
	s.record(ctx, Entry{name: name, Type: "AuthenticationSucceeded", UserID: &user.ID, shortOverview: cameFrom(info.RemoteAddress)})
}

// SignInFailed records a sign-in refused for name with info, from its
// RemoteAddress, naming its app and device when known.
func (s *Store) SignInFailed(ctx context.Context, name string, info accounts.DeviceInfo) {
	phrase := say("signInFailed", words(name))
	if device, ok := on(info); ok {
		phrase = say("signInFailedFrom", words(name), device)
	}
	s.record(ctx, Entry{name: phrase, Type: "AuthenticationFailed", shortOverview: cameFrom(info.RemoteAddress), Severity: Error})
}

// BackOnline records that user's device, which stayed signed in, is back
// online (see accounts.Store.OnBackOnline), as Jellyfin's SessionStarted.
func (s *Store) BackOnline(user accounts.User, device accounts.Device) {
	app, _ := on(device.DeviceInfo)
	s.record(context.Background(), Entry{name: say("backOnline", words(user.Name), app), Type: "SessionStarted", UserID: &user.ID,
		shortOverview: cameFrom(device.RemoteAddress)})
}

// SignedOut records a sign-out (see accounts.Store.OnSignOut), as
// Jellyfin's SessionEnded: an entry per device, naming the address it was
// last used from, or one per account signed out everywhere, listing its
// devices. The devices of a deleted account have none: the account's
// deletion is recorded.
func (s *Store) SignedOut(out accounts.SignOut) {
	ctx := context.Background()
	switch out.Reason {
	case accounts.SignedOutDeleted:
		return
	case accounts.SignedOutPassword, accounts.SignedOutDisabled:
		key := "signedOutPassword"
		if out.Reason == accounts.SignedOutDisabled {
			key = "signedOutDisabled"
		}
		var users []accounts.ID
		byUser := map[accounts.ID][]accounts.SignedOutDevice{}
		for _, d := range out.Devices {
			if _, ok := byUser[d.UserID]; !ok {
				users = append(users, d.UserID)
			}
			byUser[d.UserID] = append(byUser[d.UserID], d)
		}
		for _, user := range users {
			devices := byUser[user]
			list := make([]arg, len(devices))
			for i, d := range devices {
				if device, ok := on(d.DeviceInfo); ok {
					list[i] = device
				} else {
					list[i] = arg{Phrase: "app.unnamedListed"}
				}
			}
			s.record(ctx, Entry{name: say(key, words(devices[0].UserName)), Type: "SessionEnded", UserID: &user,
				shortOverview: say("devices", arg{List: list})})
		}
		return
	}
	for _, d := range out.Devices {
		device, _ := on(d.DeviceInfo)
		name := say("signedOut", words(d.UserName), device)
		switch {
		case out.Reason == accounts.SignedOutUnused && out.Days == 1:
			name = say("signedOutUnusedDay", words(d.UserName), device)
		case out.Reason == accounts.SignedOutUnused:
			name = say("signedOutUnused", words(d.UserName), device, number(out.Days))
		case out.Reason == accounts.SignedOutLimit:
			name = say("signedOutLimit", words(d.UserName), device, number(accounts.MaxUserDevices))
		case out.Reason == accounts.SignedOutBy && out.By.ID == d.UserID:
		case out.Reason == accounts.SignedOutBy && out.By.Name == "":
			name = say("signedOutByAdministrator", words(d.UserName), device)
		case out.Reason == accounts.SignedOutBy:
			name = say("signedOutBy", words(out.By.Name), words(d.UserName), device)
		}
		s.record(ctx, Entry{name: name, Type: "SessionEnded", UserID: &d.UserID, shortOverview: cameFrom(d.RemoteAddress)})
	}
}

// SignInRefusedRemote records that user, who proved who they are, was
// refused a sign-in from address, outside the local network, which they
// may not connect from (see accounts.User.RemoteAccess). It is a failed
// sign-in, about the user. Jellyfin only logs it.
func (s *Store) SignInRefusedRemote(ctx context.Context, user accounts.User, address string) {
	s.record(ctx, Entry{name: say("signInRefusedRemote", words(user.Name)), Type: "AuthenticationFailed", UserID: &user.ID, shortOverview: cameFrom(address),
		Severity: Warning})
}

// PlaybackStarted records that user started playing title, the item item,
// on device.
func (s *Store) PlaybackStarted(ctx context.Context, user accounts.User, title, item, device string) {
	s.played(ctx, "videoStarted", "VideoPlayback", user, title, item, device)
}

// PlaybackStopped records that user stopped playing title on device.
func (s *Store) PlaybackStopped(ctx context.Context, user accounts.User, title, item, device string) {
	s.played(ctx, "videoStopped", "VideoPlaybackStopped", user, title, item, device)
}

// AudioStarted records that user started playing a track or an audiobook,
// title, the item item, on device, as Jellyfin records audio.
func (s *Store) AudioStarted(ctx context.Context, user accounts.User, title, item, device string) {
	s.played(ctx, "audioStarted", "AudioPlayback", user, title, item, device)
}

// AudioStopped records that user stopped playing a track or an audiobook.
func (s *Store) AudioStopped(ctx context.Context, user accounts.User, title, item, device string) {
	s.played(ctx, "audioStopped", "AudioPlaybackStopped", user, title, item, device)
}

// played records that user played title, the item item, on device, as the
// phrase of key names it, an entry of type kind.
func (s *Store) played(ctx context.Context, key, kind string, user accounts.User, title, item, device string) {
	s.record(ctx, Entry{name: sayTitled(key, 1, words(user.Name), words(title), words(device)), Type: kind, UserID: &user.ID, ItemID: &item})
}

// UserCreated records a new account.
func (s *Store) UserCreated(ctx context.Context, user accounts.User) {
	s.record(ctx, Entry{name: say("userCreated", words(user.Name)), Type: "UserCreated", UserID: &user.ID})
}

// UserJoined records an account a guest created from address through
// invite, naming the administrator who created the invite, if they still
// exist.
func (s *Store) UserJoined(ctx context.Context, user accounts.User, invite accounts.Invite, address string) {
	name := say("userJoined", words(user.Name))
	if creator := invite.CreatedBy; creator != nil {
		name = say("userJoinedThrough", words(user.Name), words(creator.Name))
	}
	s.record(ctx, Entry{name: name, Type: "UserCreated", UserID: &user.ID, shortOverview: cameFrom(address)})
}

// UserDeleted records a deleted account. Like Jellyfin's, the entry is
// about no user: the user no longer exists.
func (s *Store) UserDeleted(ctx context.Context, name string) {
	s.record(ctx, Entry{name: say("userDeleted", words(name)), Type: "UserDeleted"})
}

// UserChanged records a change to an account other than its password.
func (s *Store) UserChanged(ctx context.Context, user accounts.User) {
	s.record(ctx, Entry{name: say("userChanged", words(user.Name)), Type: "UserPolicyUpdated", UserID: &user.ID})
}

// AccountEnded records that user's account reached its end, date or exact
// time, from which it is refused as a disabled one is. Jellyfin has no
// such entry.
func (s *Store) AccountEnded(ctx context.Context, user accounts.User) {
	s.record(ctx, Entry{name: say("accountEnded", words(user.Name)), Type: "UserEnded", UserID: &user.ID})
}

// PasswordChanged records a new password for user.
func (s *Store) PasswordChanged(ctx context.Context, user accounts.User) {
	s.record(ctx, Entry{name: say("passwordChanged", words(user.Name)), Type: "UserPasswordChanged", UserID: &user.ID})
}

// TwoStepTurnedOn records that user turned two-step sign-in on.
func (s *Store) TwoStepTurnedOn(ctx context.Context, user accounts.User) {
	s.record(ctx, Entry{name: say("twoStepOn", words(user.Name)), Type: "UserTwoStepOn", UserID: &user.ID})
}

// TwoStepTurnedOff records that two-step sign-in was turned off for user,
// by them or by the administrator named by.
func (s *Store) TwoStepTurnedOff(ctx context.Context, user accounts.User, by string) {
	e := Entry{name: say("twoStepOff", words(user.Name)), Type: "UserTwoStepOff", UserID: &user.ID}
	if by != user.Name {
		e.name, e.Severity = say("twoStepOffFor", words(by), words(user.Name)), Warning
	}
	s.record(ctx, e)
}

// RecoveryCodeUsed records that user signed in from address with a
// recovery code instead of their authenticator app.
func (s *Store) RecoveryCodeUsed(ctx context.Context, user accounts.User, address string) {
	s.record(ctx, Entry{name: say("recoveryCodeUsed", words(user.Name)), Type: "UserRecoveryCodeUsed", UserID: &user.ID, shortOverview: cameFrom(address),
		Severity: Warning})
}

// sections names the sections of a group's page, by the names of
// accounts.GroupChanges.Sections, separated by commas.
func sections(names []string) arg {
	list := make([]arg, 0, len(names))
	for _, section := range names {
		list = append(list, named("section."+section, section))
	}
	return arg{List: list}
}

// GroupCreated records a new user group.
func (s *Store) GroupCreated(ctx context.Context, group accounts.Group) {
	s.record(ctx, Entry{name: say("groupCreated", words(group.Name)), Type: "GroupCreated"})
}

// GroupChanged records a change to a user group, naming the sections of
// its page changed (accounts.GroupChanges.Sections).
func (s *Store) GroupChanged(ctx context.Context, group accounts.Group, changed []string) {
	s.record(ctx, Entry{name: say("groupChanged", words(group.Name), sections(changed)), Type: "GroupChanged"})
}

// GroupDeleted records a deleted user group, whose members kept its values
// as their own.
func (s *Store) GroupDeleted(ctx context.Context, name string) {
	s.record(ctx, Entry{name: say("groupDeleted", words(name)), Type: "GroupDeleted"})
}

// GroupMemberAdded records that user joined the group named group.
func (s *Store) GroupMemberAdded(ctx context.Context, user accounts.User, group string) {
	s.record(ctx, Entry{name: say("groupMemberAdded", words(user.Name), words(group)), Type: "GroupMemberAdded", UserID: &user.ID})
}

// GroupMemberRemoved records that user left the group named group, keeping
// its values as their own.
func (s *Store) GroupMemberRemoved(ctx context.Context, user accounts.User, group string) {
	s.record(ctx, Entry{name: say("groupMemberRemoved", words(user.Name), words(group)), Type: "GroupMemberRemoved", UserID: &user.ID})
}

// GroupMemberDetached records that user no longer follows the group named
// group in detached (accounts.GroupSections): they keep their own values
// there. app names the Jellyfin app a change detached them from, empty
// when an administrator made the sections their own.
func (s *Store) GroupMemberDetached(ctx context.Context, user accounts.User, group string, detached []string, app string) {
	name := say("groupMemberDetached", words(user.Name), words(group), sections(detached))
	if app != "" {
		name = say("groupMemberDetachedFrom", words(user.Name), words(group), sections(detached), words(app))
	}
	s.record(ctx, Entry{name: name, Type: "GroupMemberDetached", UserID: &user.ID})
}

// GroupMemberFollows records that user follows the group named group again
// in followed (accounts.GroupSections), taking its values back.
func (s *Store) GroupMemberFollows(ctx context.Context, user accounts.User, group string, followed []string) {
	s.record(ctx, Entry{name: say("groupMemberFollows", words(user.Name), words(group), sections(followed)), Type: "GroupMemberFollows", UserID: &user.ID})
}

// LimitsReset records that the administrator named by put the settings a
// group holds of user back to a new user's (Reset to defaults). Jellyfin
// has no such entry: it is a change of the user's policy.
func (s *Store) LimitsReset(ctx context.Context, user accounts.User, by string) {
	s.record(ctx, Entry{name: say("limitsReset", words(by), words(user.Name)), Type: "UserPolicyUpdated", UserID: &user.ID})
}

// GroupReset records that the administrator named by put the settings of
// group back to a new user's.
func (s *Store) GroupReset(ctx context.Context, group accounts.Group, by string) {
	s.record(ctx, Entry{name: say("groupReset", words(by), words(group.Name)), Type: "GroupChanged"})
}

// SettingsSaved records that administrator saved the server settings.
func (s *Store) SettingsSaved(ctx context.Context, administrator string) {
	s.record(ctx, Entry{name: say("settingsSaved", words(administrator)), Type: "ServerConfigurationUpdated"})
}

// LibraryOrderApplied records that administrator applied the order of
// Content › Libraries to every user, clearing the orders users saved
// themselves, users of them. Jellyfin has no such entry: it has no order
// an administrator sets for every user.
func (s *Store) LibraryOrderApplied(ctx context.Context, administrator string, users int) {
	s.record(ctx, Entry{name: say("libraryOrderApplied", words(administrator), number(users)), Type: "ServerConfigurationUpdated"})
}

// MetricsTokenMade records that administrator made a new metrics token,
// never the token.
func (s *Store) MetricsTokenMade(ctx context.Context, administrator string) {
	s.record(ctx, Entry{name: say("metricsTokenMade", words(administrator)), Type: "ServerConfigurationUpdated"})
}

// BackupRestored records, in the database restored, that administrator
// restored the database backup file.
func (s *Store) BackupRestored(ctx context.Context, administrator, file string) {
	s.record(ctx, Entry{name: say("backupRestored", words(administrator), words(file)), Type: "BackupRestored", Severity: Warning})
}

// BackupRestoredAtSetup records, in the database restored, that the
// database backup file was restored from the setup page, before any
// administrator existed.
func (s *Store) BackupRestoredAtSetup(ctx context.Context, file string) {
	s.record(ctx, Entry{name: say("backupRestoredAtSetup", words(file)), Type: "BackupRestored", Severity: Warning})
}

// ServerRestarted records that administrator restarted Polyfin from the
// admin app, before it stops.
func (s *Store) ServerRestarted(ctx context.Context, administrator string) {
	s.record(ctx, Entry{name: say("serverRestarted", words(administrator)), Type: "ServerRestarted"})
}

// SigningSecretReplaced records that administrator made a new signing
// secret from the admin app, which restarts Polyfin, before it stops.
func (s *Store) SigningSecretReplaced(ctx context.Context, administrator string) {
	s.record(ctx, Entry{name: say("signingSecretReplaced", words(administrator)), Type: "ServerRestarted"})
}

// DesktopUpdateStarted records that administrator had Polyfin Desktop
// install version, which stops Polyfin.
func (s *Store) DesktopUpdateStarted(ctx context.Context, administrator, version string) {
	s.record(ctx, Entry{name: say("desktopUpdateStarted", words(administrator), words(version)), Type: "ServerUpdateStarted"})
}

// UpdateToolAsked records that administrator asked the update tool to
// update now, before the request is sent: a tool that replaces Polyfin's
// own container may stop Polyfin before it answers.
func (s *Store) UpdateToolAsked(ctx context.Context, administrator string) {
	s.record(ctx, Entry{name: say("updateToolAsked", words(administrator)), Type: "ServerUpdateStarted"})
}

// SecretRevealed records that user had a stored secret shown, by its name
// in phrases after "secret.", never its value: one of the server's, or,
// own, their own API key.
func (s *Store) SecretRevealed(ctx context.Context, user accounts.User, secret string, own bool) {
	what := named("secret."+secret, secret)
	e := Entry{name: say("secretRevealed", words(user.Name), what), Type: "SecretRevealed"}
	if own {
		e.UserID = &user.ID
	}
	s.record(ctx, e)
}

// AddonInstalled records that by installed the addon name at version,
// for the server or for themselves.
func (s *Store) AddonInstalled(ctx context.Context, by accounts.User, name, version string, shared bool) {
	key := "addonInstalledOwn"
	if shared {
		key = "addonInstalledShared"
	}
	s.record(ctx, Entry{name: say(key, words(by.Name), words(name)), Type: "AddonInstalled", shortOverview: say("version", words(version)),
		UserID: owner(by, shared)})
}

// AddonRemoved records that by removed the addon name.
func (s *Store) AddonRemoved(ctx context.Context, by accounts.User, name string, shared bool) {
	key := "addonRemovedOwn"
	if shared {
		key = "addonRemovedShared"
	}
	s.record(ctx, Entry{name: say(key, words(by.Name), words(name)), Type: "AddonUninstalled", UserID: owner(by, shared)})
}

// AddonRenamed records that by gave the addon named from the name to, a
// server addon or their own.
func (s *Store) AddonRenamed(ctx context.Context, by accounts.User, from, to string, shared bool) {
	s.record(ctx, Entry{name: say("addonRenamed", words(by.Name), words(from), words(to)), Type: "AddonRenamed", UserID: owner(by, shared)})
}

// AddonUsedBy records that by changed who uses the server addon name (see
// addons.UsedBy): everyone, or only the groups and users users names,
// none for no one.
func (s *Store) AddonUsedBy(ctx context.Context, by accounts.User, name string, everyone bool, users []string) {
	var entry *phrase
	switch {
	case everyone:
		entry = say("addonUsedByEveryone", words(by.Name), words(name))
	case len(users) == 0:
		entry = say("addonUsedByNoOne", words(by.Name), words(name))
	default:
		entry = say("addonUsedBy", words(by.Name), words(name), words(strings.Join(users, ", ")))
	}
	s.record(ctx, Entry{name: entry, Type: "AddonUsedByChanged"})
}

// owner is the user an addon entry is about: the user whose own addon it
// is, none for the server's.
func owner(by accounts.User, shared bool) *accounts.ID {
	if shared {
		return nil
	}
	return &by.ID
}

// RecordingScheduled records that user scheduled the recording of title,
// one programme or a series.
func (s *Store) RecordingScheduled(ctx context.Context, user accounts.User, title string) {
	s.record(ctx, Entry{name: say("recordingScheduled", words(user.Name), words(title)), Type: "RecordingScheduled", UserID: &user.ID})
}

// RecordingDeleted records that user deleted the recording of title.
func (s *Store) RecordingDeleted(ctx context.Context, user accounts.User, title string) {
	s.record(ctx, Entry{name: say("recordingDeleted", words(user.Name), words(title)), Type: "RecordingDeleted", UserID: &user.ID})
}

// The types of the entries about share links, which Jellyfin does not
// have.
const (
	ShareLinkCreated = "ShareLinkCreated"
	ShareLinkRevoked = "ShareLinkRevoked"
	ShareLinkExpired = "ShareLinkExpired"
	SharedPlayback   = "SharedLinkPlayback"
)

// ShareLinkMade records that the user of link shared its title.
func (s *Store) ShareLinkMade(ctx context.Context, link accounts.ShareLink) {
	s.record(ctx, linkEntry("shareLinkMade", ShareLinkCreated, link))
}

// ShareLinkRevokedBy records that by revoked link, theirs or another
// user's.
func (s *Store) ShareLinkRevokedBy(ctx context.Context, link accounts.ShareLink, by accounts.User) {
	e := linkEntry("shareLinkRevoked", ShareLinkRevoked, link)
	if by.ID != link.User.ID {
		e.shortOverview = say("revokedBy", words(by.Name))
	}
	s.record(ctx, e)
}

// ShareLinkExpiredAt records that link expired.
func (s *Store) ShareLinkExpiredAt(ctx context.Context, link accounts.ShareLink) {
	s.record(ctx, linkEntry("shareLinkExpired", ShareLinkExpired, link))
}

// SharedPlayed records that a guest without an account, from address,
// played the title of link.
func (s *Store) SharedPlayed(ctx context.Context, link accounts.ShareLink, address string) {
	e := linkEntry("sharedPlayed", SharedPlayback, link)
	e.shortOverview = cameFrom(address)
	s.record(ctx, e)
}

// linkEntry is the entry of type kind about link, as the phrase of key
// names its user, then its title.
func linkEntry(key, kind string, link accounts.ShareLink) Entry {
	return Entry{name: sayTitled(key, 1, words(link.User.Name), words(link.Title)), Type: kind, UserID: &link.User.ID, ItemID: new(link.Item.String())}
}

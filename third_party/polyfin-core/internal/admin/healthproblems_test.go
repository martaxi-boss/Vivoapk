package admin

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/localfiles"
	"github.com/moodiness/polyfin/internal/notifications"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/tasks"
)

// switchPinger is a database that stops answering once down is set.
type switchPinger struct{ down *atomic.Bool }

func (p switchPinger) Ping(context.Context) error {
	if p.down.Load() {
		return errors.New("connection refused")
	}
	return nil
}

// The admin API tells the problems System › Health shows, errors first,
// with what the admin app names them by and the place that describes them;
// notifications tell the same, in the server language. Keys stored
// unencrypted stop counting once a key is set; a local folder Polyfin
// cannot read is an error; with the database down, it alone is told.
func TestHealthProblemsAreThoseTheHealthPageShows(t *testing.T) {
	t.Parallel()
	addon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"id": "own", "name": "Own TV", "version": "1.0.0", "resources": ["catalog"],
			"catalogs": [{"type": "movie", "id": "top", "name": "Top"}]}`)
	}))
	t.Cleanup(addon.Close)
	registry := tasks.New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	registry.Register(tasks.Task{Key: "Refresh", Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{"en": {Name: "Refresh things"}, "fr": {Name: "Actualiser des choses"}},
		Run:  func(context.Context) error { return errors.New("addon down") }})
	registry.Start(t.Context())
	down := new(atomic.Bool)
	var options *Options
	var store *addons.Store
	api := newTestAPI(t, 10, func(o *Options, deps testDeps) {
		o.Database = switchPinger{down}
		o.Tasks = registry
		o.Health = HealthSources{Addons: deps.client, Secrets: func(context.Context) (secrets.Report, error) {
			return secrets.Report{Plaintext: 2, Unreadable: []secrets.Unreadable{{Target: "Team pager"}}}, nil
		}}
		o.Folders = localfiles.New(deps.pool, deps.addons, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), o.Accounts.Settings, nil)
		t.Cleanup(o.Folders.Close)
		options, store = o, deps.addons
	})
	admin := api.signedIn("root", true)
	api.signedIn("sam", false)
	users, err := api.store.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	sam := users[slices.IndexFunc(users, func(u accounts.User) bool { return u.Name == "sam" })]
	// Sam's own addon is on the local network, which a member's addons may
	// not reach: checking it records the failure.
	own, err := store.Install(t.Context(), addons.Personal(sam.ID), addon.URL+"/manifest.json", false)
	if err != nil {
		t.Fatal(err)
	}
	if status := admin.raw(http.MethodPost, "/health/addons/"+own.ID.String()+"/check", "", nil); status != http.StatusOK {
		t.Fatalf("check: %d", status)
	}
	if err := registry.Run(tasks.ID("Refresh")); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, func() bool {
		info, _ := registry.Task(tasks.ID("Refresh"), "en")
		return info.Last != nil
	})
	// A local folder whose mount is missing.
	var folder struct {
		ID string `json:"id"`
	}
	if status := admin.raw(http.MethodPost, "/scopes/shared/folders", `{"name": "Shelf", "kind": "movies", "path": "`+
		filepath.Join(t.TempDir(), "gone")+`"}`, &folder); status != http.StatusCreated {
		t.Fatalf("folder: %d", status)
	}
	folderID, err := accounts.ParseID(folder.ID)
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, func() bool {
		f, err := options.Folders.Folder(t.Context(), folderID)
		return err == nil && f.Error != ""
	})

	target := "Team pager"
	want := []healthProblemJSON{
		{Key: "secrets:unreadable", Code: problemSecretsUnreadable, Tone: "error", To: "/system/health#secrets",
			Secrets: []unreadableJSON{{Target: &target}}},
		{Key: "folder:" + folder.ID, Code: problemFolder, Tone: "error", To: "/sources/shared/" + folder.ID, Name: "Shelf", Failure: "missing"},
		{Key: "addon:" + own.ID.String(), Code: problemAddon, Tone: "warning", To: "/system/health#addons", Name: "Own TV",
			Owner: &ownerJSON{ID: sam.ID.String(), Name: "sam"}, Failure: "private_network"},
		{Key: "secrets:plaintext", Code: problemSecretsPlaintext, Tone: "warning", To: "/system/health#secrets"},
		{Key: "task:Refresh", Code: problemTask, Tone: "warning", To: "/system/schedule", Task: "Refresh things"},
	}
	problems := func(language string) []healthProblemJSON {
		t.Helper()
		var answer struct {
			Problems []healthProblemJSON `json:"problems"`
		}
		if status := admin.raw(http.MethodGet, "/health/problems?language="+language, "", &answer); status != http.StatusOK {
			t.Fatalf("problems: %d", status)
		}
		return answer.Problems
	}
	if got := problems("en"); !reflect.DeepEqual(got, want) {
		t.Errorf("problems:\n%+v\nwant\n%+v", got, want)
	}
	if got := problems("fr"); len(got) != 5 || got[4].Task != "Actualiser des choses" {
		t.Errorf("tasks in French: %+v", got)
	}

	settings := api.store.Settings()
	settings.Language = "fr"
	if _, err := api.store.UpdateSettings(t.Context(), settings); err != nil {
		t.Fatal(err)
	}
	told, err := HealthProblems(*options)(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	wantTold := []notifications.Problem{
		{Key: "secrets:unreadable", Severity: notifications.SeverityError,
			Text: "1 clé enregistrée ne peut pas être déchiffrée avec POLYFIN_SECRET_KEY et compte comme absente.", Page: "/system/health#secrets"},
		{Key: "folder:" + folder.ID, Severity: notifications.SeverityError,
			Text: "Shelf\u202f: Polyfin ne peut pas lire ce dossier local. Vérifiez qu’il est monté et lisible par l’utilisateur 65532.",
			Page: "/sources/shared/" + folder.ID},
		{Key: "addon:" + own.ID.String(), Severity: notifications.SeverityWarning, Text: "Own TV (Addons de sam)\u202f: est sur un réseau local",
			Page: "/system/health#addons"},
		{Key: "secrets:plaintext", Severity: notifications.SeverityWarning,
			Text: "Les clés et jetons sont enregistrés sans chiffrement. Définissez POLYFIN_SECRET_KEY pour les chiffrer.",
			Page: "/system/health#secrets"},
		{Key: "task:Refresh", Severity: notifications.SeverityWarning, Text: "La tâche «\u202fActualiser des choses\u202f» a échoué.",
			Page: "/system/schedule"},
	}
	if !slices.Equal(told, wantTold) {
		t.Errorf("told:\n%+v\nwant\n%+v", told, wantTold)
	}

	// With a key set, keys stored unencrypted are sealed at the next start:
	// not a problem.
	withKey := *options
	withKey.Health.SecretKey = true
	if told, _ := HealthProblems(withKey)(t.Context()); len(told) != 4 || slices.ContainsFunc(told, func(p notifications.Problem) bool {
		return p.Key == "secrets:plaintext"
	}) {
		t.Errorf("with a key: %+v", told)
	}

	// Without a key, before any secret is stored: whatever is saved next
	// is stored as is, which the warning tells beforehand.
	noneYet := *options
	noneYet.Health.Secrets = func(context.Context) (secrets.Report, error) { return secrets.Report{}, nil }
	if told, _ := HealthProblems(noneYet)(t.Context()); !slices.ContainsFunc(told, func(p notifications.Problem) bool {
		return p.Key == "secrets:plaintext"
	}) {
		t.Errorf("without a key, none stored yet: %+v", told)
	}

	down.Store(true)
	if got := problems("en"); !reflect.DeepEqual(got, []healthProblemJSON{{Key: "database", Code: problemDatabase, Tone: "error",
		To: "/system/health#database"}}) {
		t.Errorf("with the database down: %+v", got)
	}
}

// A disk is short of room below 2 GB free, or below 5% of its size.
func TestDisksShortOfRoom(t *testing.T) {
	t.Parallel()
	for _, disk := range []struct {
		free, used int64
		low        bool
	}{
		{1_500_000_000, 1_000_000_000, true},
		{10_000_000_000, 990_000_000_000, true},
		{10_000_000_000, 90_000_000_000, false},
		{-1, -1, false},
	} {
		if got := lowOnSpace(disk.free, disk.used); got != disk.low {
			t.Errorf("%d free, %d used: low %v, want %v", disk.free, disk.used, got, disk.low)
		}
	}
}

// A local folder or a share Polyfin cannot watch tells why, what to do,
// and that its schedule still scans it.
func TestUnwatchedFolderText(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		failure, share, language, want string
	}{
		{"watch_limit", "", "en", "Movies: Polyfin cannot watch this local folder for changes: the system’s limit of watched folders is reached. " +
			"It is still scanned on its schedule. Raise fs.inotify.max_user_watches on the host."},
		{"watch_limit", "", "fr", "Movies\u202f: Polyfin ne peut pas surveiller les changements de ce dossier local\u202f: la limite de dossiers surveillés du système est atteinte. " +
			"Il est toujours analysé selon sa planification. Augmentez fs.inotify.max_user_watches sur l’hôte."},
		{"instance_limit", "", "en", "Movies: Polyfin cannot watch this local folder for changes: the system’s limit of watchers or of open files is reached. " +
			"It is still scanned on its schedule. Raise fs.inotify.max_user_instances on the host, or the container’s limit of open files."},
		{"open_files_limit", "", "en", "Movies: Polyfin cannot watch this local folder for changes: the system’s limit of open files is reached, " +
			"as macOS watches each folder and file through one. It is still scanned on its schedule. Raise kern.maxfilesperproc and kern.maxfiles with sysctl."},
		{"open_files_limit", "", "fr", "Movies\u202f: Polyfin ne peut pas surveiller les changements de ce dossier local\u202f: la limite de fichiers ouverts du système est atteinte, " +
			"macOS surveillant chaque dossier et fichier par l’un d’eux. Il est toujours analysé selon sa planification. Augmentez kern.maxfilesperproc et kern.maxfiles avec sysctl."},
		{"failed", "", "en", "Movies: Polyfin cannot watch this local folder for changes. It is still scanned on its schedule."},
		{"unreachable", "webdav", "en", "Movies: Polyfin cannot watch this network share for changes: it cannot be reached. " +
			"It is scanned on its schedule, and again once it answers."},
		{"unreachable", "smb", "fr", "Movies\u202f: Polyfin ne peut pas surveiller les changements de ce partage réseau\u202f: il est injoignable. " +
			"Il est analysé selon sa planification, et de nouveau dès qu’il répond."},
		{"refused", "smb", "en", "Movies: Polyfin cannot watch this network share for changes: it refuses Polyfin’s user or password. " +
			"Check them, and enter them again."},
		{"failed", "webdav", "fr", "Movies\u202f: Polyfin ne peut pas surveiller les changements de ce partage réseau. Il est toujours analysé selon sa planification."},
	} {
		p := healthProblemJSON{Code: problemFolderUnwatched, Name: "Movies", Failure: c.failure, Share: c.share}
		if got := p.text(c.language); got != c.want {
			t.Errorf("%s %s in %s:\n%s\nwant\n%s", c.failure, c.share, c.language, got, c.want)
		}
	}
}

// A host answering an error file is told with what to check: the account
// at that service, or the service itself.
func TestHostErrorFileText(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.November, 7, 20, 40, 0, 0, time.Local)
	p := healthProblemJSON{Code: problemHostErrorFile, Host: "files.example", At: &at}
	for language, want := range map[string]string{
		"en": "The host files.example answers an error file instead of the videos, since 20:40. " +
			"This often means the account at that service needs attention (a password change, a subscription, a limit reached), that the files asked are not available on it right now, or that the service is down: check it on its site.",
		"fr": "L’hôte files.example répond par un fichier d’erreur au lieu des vidéos, depuis 20:40. " +
			"Cela signifie souvent que le compte auprès de ce service demande votre attention (un changement de mot de passe, un abonnement, une limite atteinte), que les fichiers demandés n’y sont pas disponibles pour l’instant, ou que le service est en panne\u202f: vérifiez-le sur son site.",
	} {
		if got := p.text(language); got != want {
			t.Errorf("in %s:\n%s\nwant\n%s", language, got, want)
		}
	}
}

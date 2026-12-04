package accounts

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/database/unsynced"
)

// activityResolution limits how often a device's last activity is written.
const activityResolution = time.Minute

// DeviceInfo describes the app and device signing in, as sent by Jellyfin
// apps in their Authorization header.
type DeviceInfo struct {
	DeviceID      string
	DeviceName    string
	Client        string
	ClientVersion string
	RemoteAddress string
	// Provider is set for a device signed in through the identity
	// provider, which asked for whatever second step it requires.
	Provider bool
}

// The bounds of what a sign-in keeps of a device, in bytes: its
// identifier, and each of its name, its app's name and its app's version.
// The web player's identifier is its browser's user agent and a time, in
// base64: 170 to 200 bytes for the usual browsers, more than 256 past a
// user agent of 178. Names and versions are a few tens of bytes.
const (
	MaxDeviceIDBytes   = 1024
	MaxDeviceTextBytes = 256
)

// MaxUserDevices bounds the devices a user keeps signed in: past it, a
// sign-in signs out those used longest ago (see SignInDevice).
const MaxUserDevices = 100

// ErrInvalidDevice reports a sign-in from a device that passes a bound
// (see DeviceInfo.Bounded).
var ErrInvalidDevice = errors.New("invalid device")

// Bounded reports whether the device's identifier, name, app and version
// are each within the bound a sign-in keeps.
func (info DeviceInfo) Bounded() bool {
	return len(info.DeviceID) <= MaxDeviceIDBytes && len(info.DeviceName) <= MaxDeviceTextBytes &&
		len(info.Client) <= MaxDeviceTextBytes && len(info.ClientVersion) <= MaxDeviceTextBytes
}

// Capabilities are what a signed-in app reports it can play and control.
type Capabilities struct {
	PlayableMediaTypes           []string `json:"playableMediaTypes"`
	SupportedCommands            []string `json:"supportedCommands"`
	SupportsMediaControl         bool     `json:"supportsMediaControl"`
	SupportsPersistentIdentifier bool     `json:"supportsPersistentIdentifier"`
}

// DefaultCapabilities are those of an app that has not reported any yet.
func DefaultCapabilities() Capabilities {
	return Capabilities{PlayableMediaTypes: []string{}, SupportedCommands: []string{}, SupportsPersistentIdentifier: true}
}

// The bounds of each list of capabilities a device keeps: its entries, and
// the bytes of each. Jellyfin names five media types and under fifty
// commands, the longest of 22 letters.
const (
	MaxCapabilityEntries = 64
	MaxCapabilityBytes   = 64
)

// ErrInvalidCapabilities reports capabilities that pass a bound (see
// Capabilities.Bounded): SetCapabilities stores none of them, and the
// device keeps those it had.
var ErrInvalidCapabilities = errors.New("invalid capabilities")

// Bounded reports whether both lists are within MaxCapabilityEntries
// entries of MaxCapabilityBytes bytes.
func (c Capabilities) Bounded() bool {
	for _, list := range [][]string{c.PlayableMediaTypes, c.SupportedCommands} {
		if len(list) > MaxCapabilityEntries {
			return false
		}
		for _, entry := range list {
			if len(entry) > MaxCapabilityBytes {
				return false
			}
		}
	}
	return true
}

// Device is a Jellyfin app signed in as a user. Each holds one access token.
type Device struct {
	ID     ID
	UserID ID
	DeviceInfo
	Capabilities   Capabilities
	SubscriptionSource *ID `json:"-"`
	CreatedAt      time.Time
	LastActivityAt time.Time
	// Unfamiliar is set by SignInDevice only: the account signed in from
	// other device identifiers before, never from this one.
	Unfamiliar bool
}

const deviceColumns = "d.id, d.user_id, d.device_id, d.device_name, d.client, d.client_version, d.remote_address, d.capabilities, d.created_at, d.last_activity_at, d.provider, d.subscription_source_id"

func scanDevice(row pgx.Row, extra ...any) (Device, error) {
	var device Device
	var capabilities []byte
	err := row.Scan(append([]any{&device.ID, &device.UserID, &device.DeviceID, &device.DeviceName, &device.Client,
		&device.ClientVersion, &device.RemoteAddress, &capabilities, &device.CreatedAt, &device.LastActivityAt, &device.Provider, &device.SubscriptionSource}, extra...)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return device, ErrNotFound
	}
	if err != nil {
		return device, err
	}
	device.Capabilities = DefaultCapabilities()
	if err := json.Unmarshal(capabilities, &device.Capabilities); err != nil {
		return device, err
	}
	return device, nil
}

// SignInDevice issues an access token for a user on a device. Signing in
// again from the same device replaces the previous token, as Jellyfin does,
// and resets the capabilities the app reported. The device identifiers an
// account signed in from are kept after their devices sign out, so that
// the device comes back Unfamiliar when the account never used it, unless
// it is the account's first. Admin sessions opened with a token of the
// device identifier, whoever's, end (see CreateDeviceAdminSession).
//
// A device past a bound (see DeviceInfo.Bounded) is ErrInvalidDevice, and
// nothing is stored. A user keeps MaxUserDevices devices signed in: past
// them, those used longest ago, by their last activity, are signed out
// through the same path as any other sign-out, the device signing in
// never. A user who held more before the bound is brought down to it.
func (s *Store) SignInDevice(ctx context.Context, user ID, info DeviceInfo) (string, Device, error) {
	return s.signInDevice(ctx,user,info,"",nil,nil)
}

// SignInProviderDevice rechecks the native commercial user under its row
// lock, so a revocation between login and device issuance cannot revive it.
func(s *Store)SignInProviderDevice(ctx context.Context,user ID,info DeviceInfo,issuer string)(string,Device,error){
	if issuer==""{return "",Device{},ErrInvalidCredentials}
	return s.signInDevice(ctx,user,info,issuer,nil,nil)
}

// SignInBoundProviderDevice is the only commercial HTTP sign-in path.
// It checks the source AND the exact revocation generation under the
// native user row lock. A delayed pre-rotation callback cannot sign in
// after a fresh login reactivates the subscription.
func(s *Store)SignInBoundProviderDevice(ctx context.Context,user User,info DeviceInfo)(string,Device,error){
	if user.ProviderIssuer!=MegaOTTIssuer||user.LoginSource==(ID{})||!user.ProviderOnly{return "",Device{},ErrInvalidCredentials}
	return s.signInDevice(ctx,user.ID,info,user.ProviderIssuer,&user.LoginSource,&user.SubscriptionEpoch)
}
func(s *Store)signInDevice(ctx context.Context,user ID,info DeviceInfo,issuer string,selected *ID,epoch *int64)(string,Device,error){
	if !info.Bounded() {
		return "", Device{}, ErrInvalidDevice
	}
	// The device's previous token, if any, stops working.
	defer s.forgetSignIns()
	token, hash := newToken()
	var device Device
	var signedOut []SignedOutDevice
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if issuer!=""{
			// Match commercial catalogue/guide publication: source before
			// owner. A login waiting for COPY must not hold the user lock.
			// Recheck the authorization epoch under the owner lock below.
			if selected!=nil{
				if epoch==nil{return ErrDisabled}
				var found ID
				e:=tx.QueryRow(ctx,"SELECT id FROM addons WHERE id=$1 AND owner_id=$2 AND kind='xtream' AND enabled FOR SHARE",*selected,user).Scan(&found)
				if e!=nil{return ErrDisabled}
			}
			current,e:=scanUser(tx.QueryRow(ctx,"SELECT "+userColumns+" FROM users WHERE id=$1 FOR UPDATE",user))
			if e!=nil{return e}
			if current.Refused(s.now())||current.IsAdministrator||!current.ProviderOnly||current.ProviderIssuer!=issuer{return ErrDisabled}
			if selected!=nil{
				if current.SubscriptionEpoch!=*epoch{return ErrDisabled}
				// Give every commercial re-login a fresh native device ID,
				// so grants signed before a change of source cannot be reused.
				signedOut,e=deletedDevices(tx.Query(ctx,"DELETE FROM devices d USING users u WHERE u.id=d.user_id AND d.user_id=$1 AND d.device_id=$2 RETURNING "+signedOutColumns,user,info.DeviceID))
				if e!=nil{return e}
			}
		}
		var err error
		device, err = scanDevice(tx.QueryRow(ctx, `INSERT INTO devices AS d
				(user_id, token_hash, device_id, device_name, client, client_version, remote_address, provider, subscription_source_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (user_id, device_id) DO UPDATE SET
				token_hash = excluded.token_hash,
				device_name = excluded.device_name,
				client = excluded.client,
				client_version = excluded.client_version,
				remote_address = excluded.remote_address,
				capabilities = '{}',
				provider = excluded.provider,
				subscription_source_id = excluded.subscription_source_id,
				last_activity_at = greatest(d.last_activity_at, now())
			RETURNING `+deviceColumns,
			user, hash, info.DeviceID, info.DeviceName, info.Client, info.ClientVersion, info.RemoteAddress, info.Provider, selected))
		if err != nil {
			return err
		}
		// The user's sign-ins wait for one another from here to their
		// commit, so that each counts the devices the others added.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", "devices:"+user.String()); err != nil {
			return err
		}
		// The activity of a device is written once a minute while it asks
		// for anything, as one that is playing does with its progress: it
		// is among the latest, and goes after every device left unused.
		retired, err := deletedDevices(tx.Query(ctx, `DELETE FROM devices d USING users u WHERE u.id = d.user_id AND d.id IN (
				SELECT id FROM devices WHERE user_id = $1 AND id <> $2
				ORDER BY last_activity_at DESC, created_at DESC, id OFFSET $3)
			RETURNING `+signedOutColumns, user, device.ID, MaxUserDevices-1))
		if err != nil {
			return err
		}
		signedOut=append(signedOut,retired...)
		// The admin sessions taken from this device's sign-ins, this user's
		// earlier one or another user's, end: the browser's web client now
		// holds this sign-in, which the admin app takes again if asked.
		if _, err := tx.Exec(ctx, `DELETE FROM admin_sessions s USING devices d
			WHERE s.device = d.id AND d.device_id = $1`, info.DeviceID); err != nil {
			return err
		}
		// A device seen for the first time inserts its row, which another
		// sign-in from it at once waits for, and finds seen.
		var first, others bool
		if err := tx.QueryRow(ctx, `WITH others AS (SELECT EXISTS (SELECT 1 FROM seen_devices WHERE user_id = $1 AND device_id <> $2) AS seen)
			INSERT INTO seen_devices AS s (user_id, device_id) VALUES ($1, $2)
			ON CONFLICT (user_id, device_id) DO UPDATE SET last_seen_at = now()
			RETURNING s.xmax = 0, (SELECT seen FROM others)`, user, info.DeviceID).Scan(&first, &others); err != nil {
			return err
		}
		device.Unfamiliar = first && others
		_, err = tx.Exec(ctx, recordSignIn, user, info.Client)
		return err
	})
	if err != nil {
		return "", Device{}, err
	}
	// The device signs in anew: its sign-in is recorded, not its return.
	s.backs.forget(device.ID)
	s.notifySignOut(SignOut{Reason: SignedOutLimit, Devices: signedOut})
	return token, device, nil
}

// DeviceByToken resolves an access token to its device and enabled user, and
// records the activity, at most once a minute or when the device's address
// changes, never moving it backwards. A token resolved less than signInLife
// ago is not looked up again, and its user is remembered as User reads one.
// The device of an account that ended is refused, as one of a disabled
// account is, and kept: a later end date brings it back. A device found
// back online (see backOnline) is told once a request of it is served (see
// TellBackOnline).
func (s *Store) DeviceByToken(ctx context.Context, token, remoteAddress string) (Device, User, error) {
	hash := string(hashToken(token))
	now := s.now()
	entry, ok := s.signIns.device(hash, now)
	if !ok {
		generation := s.signIns.current()
		device, err := scanDevice(s.db.QueryRow(ctx, "SELECT "+deviceColumns+", "+qualifiedUserColumns("u")+`
			FROM devices d JOIN users u ON u.id = d.user_id
			WHERE d.token_hash = $1 AND NOT u.is_disabled`, []byte(hash)), entry.user.fields()...)
		if err != nil {
			return Device{}, User{}, err
		}
		entry.device, entry.at = device, now
		s.signIns.keepDevice(hash, entry, generation)
		s.signIns.keepUser(entry.user, now, generation)
	}
	if entry.user.Ended(now) {
		return Device{}, User{}, ErrNotFound
	}
	if idle, moved := now.Sub(entry.device.LastActivityAt), entry.device.RemoteAddress != remoteAddress; idle >= activityResolution || moved {
		var err error
		if s.backOnline.Load() != nil && backOnline(idle, moved) {
			err = s.touchBack(ctx, entry.device.ID, remoteAddress, now)
		} else {
			err = s.touch(ctx, entry.device.ID, remoteAddress, now)
		}
		if err != nil {
			return Device{}, User{}, err
		}
		s.signIns.touched(hash, entry.device, now, remoteAddress)
		entry.device.LastActivityAt, entry.device.RemoteAddress = latest(entry.device.LastActivityAt, now), remoteAddress
		entry.user.active(now, entry.device.Client)
	}
	return entry.device, entry.user, nil
}

// touched writes a device's activity at $3 from the address $2, the
// device's identifier $1, and its user's: the user's app moves with the
// time only.
const touched = `WITH touched AS (
		UPDATE devices SET last_activity_at = greatest(last_activity_at, $3), remote_address = $2 WHERE id = $1 RETURNING user_id, client
	) UPDATE users u SET last_activity_at = $3, last_activity_app = t.client FROM touched t
	WHERE u.id = t.user_id AND (u.last_activity_at IS NULL OR u.last_activity_at < $3)`

// touch writes the activity of device, from address at now, and its
// user's. They do not wait for the disk (see unsynced.Exec).
func (s *Store) touch(ctx context.Context, device ID, address string, now time.Time) error {
	_, err := unsynced.Exec(ctx, s.db, touched, device, address, now)
	return err
}

// touchBack writes the activity of a device that may be back online, as
// touch does, and remembers it back (see TellBackOnline) by the activity
// and address the device held: its row is locked first, so that of the
// requests that come back together, only the first finds it back. It is
// remembered before the commit, while the row is held: a sign-in or a
// sign-out of the device, which waits for the row, forgets it after.
func (s *Store) touchBack(ctx context.Context, device ID, address string, now time.Time) error {
	back := false
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// The activity does not wait for the disk, as touch's does not
		// (see unsynced.Exec): the transaction writes nothing else.
		if _, err := tx.Exec(ctx, "SELECT set_config('synchronous_commit', 'off', true)"); err != nil {
			return err
		}
		var before time.Time
		var was string
		err := tx.QueryRow(ctx, "SELECT last_activity_at, remote_address FROM devices WHERE id = $1 FOR UPDATE", device).Scan(&before, &was)
		if errors.Is(err, pgx.ErrNoRows) {
			// Signed out meanwhile.
			return nil
		}
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, touched, device, address, now); err != nil {
			return err
		}
		if back = backOnline(now.Sub(before), was != address); back {
			s.backs.add(device)
		}
		return nil
	})
	if err != nil && back {
		// Not committed: the device's return is not either.
		s.backs.take(device)
	}
	return err
}

// BackOnlineAfter is how long a device stays unused before its next
// request finds it back online. Apps in use ask for something at least
// every minute, and report playback every few seconds: an hour passes the
// pauses of an evening, and finds an app opened again the next day.
const BackOnlineAfter = time.Hour

// backOnline tells whether a device unused for idle, its address moved or
// not, is back online: after BackOnlineAfter, or from another address
// after a quiet minute, so that a phone switching networks while in use,
// or an app whose requests come from two addresses at once, is not. The
// activity is written at most once a minute: only two minutes since the
// last write make sure that no request came for a minute.
func backOnline(idle time.Duration, moved bool) bool {
	return idle >= BackOnlineAfter || moved && idle >= 2*activityResolution
}

// OnBackOnline has f told of each device back online, with its user: a
// device unused for BackOnlineAfter, or from another address after a quiet
// minute (see backOnline), once a request of it is served (see
// TellBackOnline). f is told on the request's path: it must not wait.
func (s *Store) OnBackOnline(f func(User, Device)) {
	s.backOnline.Store(&f)
}

// TellBackOnline tells OnBackOnline's function that device, which a
// request of user's is served for, is back online, when DeviceByToken found
// it back and no served request told it yet. Callers tell it once their
// own checks let the request through: a request refused, for the user's
// network or hours, tells nothing, and the device stays to be told by the
// next one served. With no device found back, it reads one counter.
func (s *Store) TellBackOnline(user User, device Device) {
	if s.backs.pending.Load() == 0 || !s.backs.take(device.ID) {
		return
	}
	if f := s.backOnline.Load(); f != nil {
		(*f)(user, device)
	}
}

// backs are the devices found back online that no served request told
// yet (see TellBackOnline): pending counts them, so that a request finds
// none without the lock. They are as many as the devices resolved at most,
// and forgotten with their sign-out.
type backs struct {
	pending atomic.Int64
	mu      sync.Mutex
	devices map[ID]struct{}
}

func (b *backs) add(device ID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.devices == nil || len(b.devices) >= maxSignIns {
		b.devices = map[ID]struct{}{}
	}
	b.devices[device] = struct{}{}
	b.pending.Store(int64(len(b.devices)))
}

// take reports whether device was found back and not told yet, and
// forgets it.
func (b *backs) take(device ID) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.devices[device]; !ok {
		return false
	}
	delete(b.devices, device)
	b.pending.Store(int64(len(b.devices)))
	return true
}

// forget forgets device, signed in anew or signed out.
func (b *backs) forget(device ID) {
	if b.pending.Load() == 0 {
		return
	}
	b.take(device)
}

// SignOutDevice revokes an access token, as its app signs out.
func (s *Store) SignOutDevice(ctx context.Context, token string) error {
	devices, err := deletedDevices(s.db.Query(ctx, "DELETE FROM devices d USING users u WHERE u.id = d.user_id AND d.token_hash = $1 RETURNING "+signedOutColumns,
		hashToken(token)))
	s.forgetSignIns()
	if err == nil {
		s.notifySignOut(SignOut{Reason: SignedOutByApp, Devices: devices})
	}
	return err
}

// RevokeDevice signs a user's device out, by the user themselves or the
// administrator by.
func (s *Store) RevokeDevice(ctx context.Context, user, device ID, by User) error {
	devices, err := deletedDevices(s.db.Query(ctx, "DELETE FROM devices d USING users u WHERE u.id = d.user_id AND d.id = $1 AND d.user_id = $2 RETURNING "+signedOutColumns,
		device, user))
	s.forgetSignIns()
	switch {
	case err != nil:
		return err
	case len(devices) == 0:
		return ErrNotFound
	}
	s.notifySignOut(SignOut{Reason: SignedOutBy, By: by, Devices: devices})
	return nil
}

// signedOutColumns are what a deletion of devices d, joined with their
// users u, returns for deletedDevices.
const signedOutColumns = "d.id, d.user_id, u.name, d.device_id, d.device_name, d.client, d.client_version, d.remote_address"

// deletedDevices collects the devices a deletion returns, by
// signedOutColumns.
func deletedDevices(rows pgx.Rows, err error) ([]SignedOutDevice, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (SignedOutDevice, error) {
		var d SignedOutDevice
		err := row.Scan(&d.ID, &d.UserID, &d.UserName, &d.DeviceID, &d.DeviceName, &d.Client, &d.ClientVersion, &d.RemoteAddress)
		return d, err
	})
}

// Devices lists a user's signed-in devices, most recently active first.
func (s *Store) Devices(ctx context.Context, user ID) ([]Device, error) {
	rows, err := s.db.Query(ctx, "SELECT "+deviceColumns+" FROM devices d WHERE d.user_id = $1 ORDER BY d.last_activity_at DESC, d.id", user)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Device, error) { return scanDevice(row) })
}

// Device returns a signed-in device by its identifier: as its token
// resolved, when that was less than signInLife ago.
func (s *Store) Device(ctx context.Context, id ID) (Device, error) {
	if device, ok := s.signIns.deviceByID(id, s.now()); ok {
		return device, nil
	}
	return scanDevice(s.db.QueryRow(ctx, "SELECT "+deviceColumns+" FROM devices d WHERE d.id = $1", id))
}

// SignedIn reports whether the device of identifier id is signed in: as
// it was found less than signInLife ago, else as the database tells. The
// media requests that carry a grant given to a device ask at every range
// and segment, and a device signed out since is refused from its next
// request (see forgetSignIns). Only devices found are remembered, as only
// tokens that resolved are.
func (s *Store) SignedIn(ctx context.Context, id ID) (bool, error) {
	now := s.now()
	if s.signIns.signedIn(id, now) {
		return true, nil
	}
	generation := s.signIns.current()
	var found bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM devices WHERE id = $1)", id).Scan(&found); err != nil || !found {
		return false, err
	}
	s.signIns.keepSignedIn(id, now, generation)
	return true, nil
}

// SetCapabilities records what a signed-in app reported it supports.
func (s *Store) SetCapabilities(ctx context.Context, device ID, capabilities Capabilities) error {
	// Requests carry the device, capabilities included.
	defer s.signIns.forgetDevice(device)
	if !capabilities.Bounded() {
		return ErrInvalidCapabilities
	}
	if capabilities.PlayableMediaTypes == nil {
		capabilities.PlayableMediaTypes = []string{}
	}
	if capabilities.SupportedCommands == nil {
		capabilities.SupportedCommands = []string{}
	}
	encoded, err := json.Marshal(capabilities)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, "UPDATE devices SET capabilities = $2 WHERE id = $1", device, encoded)
	return err
}

// ListedDevice is a signed-in device as administrators see it: with the
// name of its user and the name an administrator gave its device
// identifier, nil when none.
type ListedDevice struct {
	Device
	UserName   string
	CustomName *string
}

// DeviceOptions are what an administrator set for a device identifier, as
// Jellyfin's DeviceOptions; ID numbers them in the order they were made.
type DeviceOptions struct {
	ID         int
	DeviceID   string
	CustomName *string
}

// maxDeviceNameLength bounds the names administrators give devices.
const maxDeviceNameLength = 256

// ErrInvalidDeviceName reports a device name longer than
// maxDeviceNameLength, or a device identifier that is empty or as long.
var ErrInvalidDeviceName = errors.New("invalid device name")

// AllDevices lists every signed-in device of every user, or those of
// deviceID when it is not empty, most recently active first.
func (s *Store) AllDevices(ctx context.Context, deviceID string) ([]ListedDevice, error) {
	rows, err := s.db.Query(ctx, "SELECT "+deviceColumns+`, u.name, o.custom_name
		FROM devices d JOIN users u ON u.id = d.user_id LEFT JOIN device_options o ON o.device_id = d.device_id
		WHERE $1 = '' OR d.device_id = $1
		ORDER BY d.last_activity_at DESC, d.device_id, d.id`, deviceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ListedDevice, error) {
		var listed ListedDevice
		device, err := scanDevice(row, &listed.UserName, &listed.CustomName)
		listed.Device = device
		return listed, err
	})
}

// DeviceApps lists the apps every user is signed in with, by the name they
// send in the Client field of their authorization: each once whatever its
// letter case, spelled as on the most recently active of its devices, by
// name whatever the case.
func (s *Store) DeviceApps(ctx context.Context) ([]string, error) {
	rows, err := s.db.Query(ctx, `SELECT client FROM devices WHERE client <> ''
		GROUP BY client ORDER BY max(last_activity_at) DESC, client`)
	if err != nil {
		return nil, err
	}
	clients, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	apps := make([]string, 0, len(clients))
	for _, client := range clients {
		if !slices.ContainsFunc(apps, func(app string) bool { return strings.EqualFold(app, client) }) {
			apps = append(apps, client)
		}
	}
	slices.SortFunc(apps, func(a, b string) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a), strings.ToLower(b)), cmp.Compare(a, b))
	})
	return apps, nil
}

// SignOutDeviceID signs out every user signed in on a device identifier,
// by the administrator by, through the same path as any other sign-out,
// and returns how many.
func (s *Store) SignOutDeviceID(ctx context.Context, deviceID string, by User) (int, error) {
	devices, err := deletedDevices(s.db.Query(ctx, "DELETE FROM devices d USING users u WHERE u.id = d.user_id AND d.device_id = $1 RETURNING "+signedOutColumns,
		deviceID))
	s.forgetSignIns()
	if err != nil {
		return 0, err
	}
	s.notifySignOut(SignOut{Reason: SignedOutBy, By: by, Devices: devices})
	return len(devices), nil
}

// DeviceOptions returns what an administrator set for a device identifier;
// ErrNotFound when nothing was ever set.
func (s *Store) DeviceOptions(ctx context.Context, deviceID string) (DeviceOptions, error) {
	options := DeviceOptions{DeviceID: deviceID}
	err := s.db.QueryRow(ctx, "SELECT id, custom_name FROM device_options WHERE device_id = $1", deviceID).
		Scan(&options.ID, &options.CustomName)
	if errors.Is(err, pgx.ErrNoRows) {
		return DeviceOptions{}, ErrNotFound
	}
	return options, err
}

// SetDeviceName names a device identifier for administrators; nil or an
// empty name removes the name.
func (s *Store) SetDeviceName(ctx context.Context, deviceID string, name *string) error {
	if name != nil && *name == "" {
		name = nil
	}
	if deviceID == "" || len(deviceID) > maxDeviceNameLength || name != nil && utf8.RuneCountInString(*name) > maxDeviceNameLength {
		return ErrInvalidDeviceName
	}
	_, err := s.db.Exec(ctx, `INSERT INTO device_options (device_id, custom_name) VALUES ($1, $2)
		ON CONFLICT (device_id) DO UPDATE SET custom_name = excluded.custom_name`, deviceID, name)
	return err
}

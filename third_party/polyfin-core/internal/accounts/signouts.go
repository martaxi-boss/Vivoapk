package accounts

// SignOutReason tells why devices were signed out (see OnSignOut).
type SignOutReason int

const (
	// SignedOutByApp is a device whose app signed out, through the
	// Jellyfin API or Silo.
	SignedOutByApp SignOutReason = iota
	// SignedOutBy is a device signed out from a list of devices, by its
	// own user or an administrator (SignOut.By).
	SignedOutBy
	// SignedOutUnused is a device left unused for SignOut.Days (see
	// SignOutInactiveDevices).
	SignedOutUnused
	// SignedOutLimit is a device signed out by a sign-in past
	// MaxUserDevices.
	SignedOutLimit
	// SignedOutPassword is an account signed out everywhere by a new
	// password, but the sign-in that set it.
	SignedOutPassword
	// SignedOutDisabled is an account signed out everywhere by being
	// disabled.
	SignedOutDisabled
	// SignedOutDeleted is an account deleted with its devices.
	SignedOutDeleted
)

// SignOut is the devices one sign-out ended, and why: one or more of each
// user for an account signed out everywhere, those of any user else.
type SignOut struct {
	Reason SignOutReason
	// By is who signed the devices out, for SignedOutBy.
	By User
	// Days is how long the devices were left unused, for SignedOutUnused.
	Days    int
	Devices []SignedOutDevice
}

// SignedOutDevice is a device signed out, as it was: its user, by name,
// and the address it was last used from.
type SignedOutDevice struct {
	ID       ID
	UserID   ID
	UserName string
	DeviceInfo
}

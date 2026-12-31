package app

import "strings"

// FriendlyErr presents a user-actionable summary and hint while keeping raw details optional.
type FriendlyErr struct {
	Summary string `json:"summary"`
	Hint    string `json:"hint,omitempty"`
	Detail  string `json:"detail"`
}

// FriendlyError translates low-level errors into actionable user messages.
func FriendlyError(err error) FriendlyErr {
	if err == nil {
		return FriendlyErr{}
	}
	raw := err.Error()
	low := strings.ToLower(raw)

	switch {
	case strings.Contains(low, "close these apps before restoring"), strings.Contains(low, "close these apps before rolling back"):
		return FriendlyErr{
			Summary: "Close the apps first.",
			Hint:    "Quit Claude and Antigravity completely, including their tray icons, then try again.",
			Detail:  raw,
		}
	case strings.Contains(low, "read-only file system") || strings.Contains(low, "fast startup"):
		return FriendlyErr{
			Summary: "That folder can’t be written to.",
			Hint:    "If it is on your Windows drive, turn off Fast Startup in Windows, or pick a Linux folder.",
			Detail:  raw,
		}
	case strings.Contains(low, "no folder on this machine") || strings.Contains(low, "pathmap"):
		return FriendlyErr{
			Summary: "Some chats need a project folder on this computer.",
			Hint:    "Pick a folder for each one, or add a pair of matching folders in Settings.",
			Detail:  raw,
		}
	case strings.Contains(low, "checksum mismatch") || strings.Contains(low, "archive truncated"):
		return FriendlyErr{
			Summary: "This backup is damaged or incomplete.",
			Hint:    "Nothing on this computer was changed. Copy or download the backup again.",
			Detail:  raw,
		}
	case strings.Contains(low, "ssh host key changed"):
		return FriendlyErr{
			Summary: "Your server's identity changed, so SessionBridge did not log in.",
			Hint:    "If you rebuilt the server, remove its line from the known_hosts file in the SessionBridge config folder. If not, someone may be imitating it.",
			Detail:  raw,
		}
	case strings.Contains(low, "the server did not answer in time"):
		return FriendlyErr{
			Summary: "Your server did not answer in time.",
			Hint:    "Check that it is running and that you are online, then try again.",
			Detail:  raw,
		}
	case strings.Contains(low, "ssh handshake") || strings.Contains(low, "unable to authenticate") || strings.Contains(low, "bad credentials"):
		return FriendlyErr{
			Summary: "Your server refused the sign-in.",
			Hint:    "Check the address, port, username and password under Your server.",
			Detail:  raw,
		}
	case strings.Contains(low, "this server backup is not encrypted"):
		return FriendlyErr{
			Summary: "This server backup is not encrypted, but encryption is turned on.",
			Hint:    "Open it only if you made it yourself: confirm in the app, or add --allow-plain on the command line.",
			Detail:  raw,
		}
	case strings.Contains(low, "wrong passphrase"):
		return FriendlyErr{
			Summary: "The passphrase doesn’t open this backup.",
			Hint:    "Use the same passphrase as on the computer that made it. You can set it under Your server.",
			Detail:  raw,
		}
	case strings.Contains(low, "another sessionbridge operation is already running"):
		return FriendlyErr{
			Summary: "SessionBridge is already busy.",
			Hint:    "Wait for the current backup, restore or sync to finish.",
			Detail:  raw,
		}
	case strings.Contains(low, "permission denied"):
		return FriendlyErr{
			Summary: "SessionBridge may not open a folder it needs.",
			Hint:    "Check who owns the folder, and start SessionBridge as your normal user.",
			Detail:  raw,
		}
	default:
		return FriendlyErr{
			Summary: raw,
			Detail:  raw,
		}
	}
}

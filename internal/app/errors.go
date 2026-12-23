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
			Summary: "Target applications must be closed first.",
			Hint:    "Quit the listed apps completely (including system tray icons and any sidecar_sdk background process) and retry.",
			Detail:  raw,
		}
	case strings.Contains(low, "read-only file system") || strings.Contains(low, "fast startup"):
		return FriendlyErr{
			Summary: "Destination folder is read-only.",
			Hint:    "If writing to a shared Windows NTFS partition from Omarchy, turn off Windows Fast Startup or pick a Linux folder.",
			Detail:  raw,
		}
	case strings.Contains(low, "no folder on this machine") || strings.Contains(low, "pathmap"):
		return FriendlyErr{
			Summary: "Some selected sessions need a destination project folder on this machine.",
			Hint:    "Pick a local project folder for each unmapped session or add a pair to PathMap.",
			Detail:  raw,
		}
	case strings.Contains(low, "checksum mismatch") || strings.Contains(low, "archive truncated"):
		return FriendlyErr{
			Summary: "Archive integrity check failed.",
			Hint:    "The archive appears incomplete or corrupted. Nothing on your machine was modified. Re-copy or re-download the archive.",
			Detail:  raw,
		}
	case strings.Contains(low, "ssh host key changed"):
		return FriendlyErr{
			Summary: "Your server's identity changed, so SessionBridge did not log in.",
			Hint:    "If you rebuilt the server, remove its line from the known_hosts file in the SessionBridge config folder. If not, someone may be imitating it.",
			Detail:  raw,
		}
	case strings.Contains(low, "ssh handshake") || strings.Contains(low, "unable to authenticate") || strings.Contains(low, "bad credentials"):
		return FriendlyErr{
			Summary: "Could not authenticate with your HostTier VPC.",
			Hint:    "Double-check the IP, SSH port, username, and password/key in HostTier VPC settings.",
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
			Summary: "Archive decryption failed.",
			Hint:    "Check the archive encryption passphrase in HostTier VPC settings.",
			Detail:  raw,
		}
	case strings.Contains(low, "another sessionbridge operation is already running"):
		return FriendlyErr{
			Summary: "Another SessionBridge operation is already running.",
			Hint:    "Wait for the active backup or restore to finish before starting a new one.",
			Detail:  raw,
		}
	case strings.Contains(low, "permission denied"):
		return FriendlyErr{
			Summary: "Permission denied accessing a required folder.",
			Hint:    "Verify folder ownership/permissions and ensure you are running as the desktop user.",
			Detail:  raw,
		}
	default:
		return FriendlyErr{
			Summary: raw,
			Detail:  raw,
		}
	}
}

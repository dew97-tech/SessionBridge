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
			Hint:    "Check the address, port, username and password under Backup storage.",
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
			Hint:    "Use the same passphrase as on the computer that made it. You can set it under Backup storage.",
			Detail:  raw,
		}
	case strings.Contains(low, "another sessionbridge operation is already running"):
		return FriendlyErr{
			Summary: "SessionBridge is already busy.",
			Hint:    "Wait for the current backup, restore or sync to finish.",
			Detail:  raw,
		}
	case strings.Contains(low, "google no longer accepts the saved sign-in"), strings.Contains(low, "google drive answered 401"):
		return FriendlyErr{
			Summary: "Google Drive needs you to sign in again.",
			Hint:    "Open Backup storage and connect Google Drive again. Your backups are still there.",
			Detail:  raw,
		}
	case strings.Contains(low, "the system keyring could not be read"):
		return FriendlyErr{
			Summary: "SessionBridge can’t open the system keyring.",
			Hint:    "The Google sign-in is kept there. Unlock the keyring and try again, or connect Google Drive again.",
			Detail:  raw,
		}
	case strings.Contains(low, "this build has no google client"):
		return FriendlyErr{
			Summary: "This copy of SessionBridge can’t sign in to Google yet.",
			Hint:    "Use a released build, or put your own google-client.json in the SessionBridge config folder.",
			Detail:  raw,
		}
	case strings.Contains(low, "google sign-in was cancelled"), strings.Contains(low, "google sign-in was not finished in time"):
		return FriendlyErr{
			Summary: "Google Drive was not connected.",
			Hint:    "The sign-in was cancelled or took too long. Connect again when you are ready.",
			Detail:  raw,
		}
	case strings.Contains(low, "google sign-in was blocked by the administrator"):
		return FriendlyErr{
			Summary: "This Google account may not use SessionBridge.",
			Hint:    "Its administrator blocks the app. Ask them, or use a personal Google account.",
			Detail:  raw,
		}
	case strings.Contains(low, "google drive access was not granted"):
		return FriendlyErr{
			Summary: "SessionBridge did not get access to Google Drive.",
			Hint:    "Connect again and tick the Google Drive box on the Google page. It covers only files SessionBridge makes.",
			Detail:  raw,
		}
	case strings.Contains(low, "google drive is full"):
		return FriendlyErr{
			Summary: "Your Google Drive is full.",
			Hint:    "Free some space there or keep fewer backups. Emptying the Drive trash helps too.",
			Detail:  raw,
		}
	case strings.Contains(low, "google drive backup folder was deleted"):
		return FriendlyErr{
			Summary: "The backup folder is gone from Google Drive.",
			Hint:    "Take it out of the Drive trash, or choose another folder under Backup storage.",
			Detail:  raw,
		}
	case strings.Contains(low, "google drive needs a backup passphrase"):
		return FriendlyErr{
			Summary: "Google Drive backups need a longer passphrase.",
			Hint:    "Use at least 12 characters, and the same passphrase on every computer.",
			Detail:  raw,
		}
	case strings.Contains(low, "accessnotconfigured"):
		return FriendlyErr{
			Summary: "The Google Drive API is not enabled for this app’s Google project.",
			Hint:    "The owner of the Google client can enable it in the Google Cloud console.",
			Detail:  raw,
		}
	case strings.Contains(low, "reach google's sign-in service"), strings.Contains(low, "reach google drive at"):
		return FriendlyErr{
			Summary: "Can’t reach Google Drive.",
			Hint:    "Check your internet connection and try again.",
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

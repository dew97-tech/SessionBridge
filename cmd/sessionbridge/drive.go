package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"

	"sessionbridge/internal/app"
	"sessionbridge/internal/browser"
)

const driveUsage = "usage: sessionbridge drive connect | status | folders | mkdir NAME | use FOLDER | passphrase [--generate] | disconnect [--everywhere]"

func runDrive(svc *app.Service, pos []string, everywhere, generate bool) error {
	sub, arg := "status", ""
	switch len(pos) {
	case 0:
	case 1:
		sub = pos[0]
	case 2:
		sub, arg = pos[0], pos[1]
	default:
		return errors.New(driveUsage)
	}
	if (arg != "") != (sub == "mkdir" || sub == "use") {
		return errors.New(driveUsage)
	}
	ctx, cancel := context.WithTimeout(context.Background(), svc.StatusTimeout())
	defer cancel()
	switch sub {
	case "status":
		st := svc.DriveStatus()
		if !st.Connected {
			fmt.Println("Google Drive: not connected")
			if !st.Available {
				fmt.Println("  " + st.Unavailable)
			}
			return nil
		}
		fmt.Printf("Google Drive: %s\n  Folder:   %s\n  In use:   %v\n", st.Email, orNone(st.FolderName), st.Active)
		if st.TokenInFile {
			fmt.Println("  Note:     this computer has no system keyring, so the sign-in is kept in secrets.json (readable only by you)")
		}
		return nil
	case "connect":
		st, err := svc.ConnectDrive(context.Background(), func(page string) {
			fmt.Printf("Sign in to Google in your browser. If it did not open, visit:\n\n%s\n\n", page)
			_ = browser.Open(page)
		})
		if err != nil {
			return err
		}
		fmt.Printf("connected as %s\n", st.Email)
		if !svc.SecretFlags().HasArchivePassphrase {
			fmt.Println("next: sessionbridge drive passphrase --generate   (or without --generate to type the one your other computer uses)")
		}
		if st.FolderID == "" {
			fmt.Println("then: sessionbridge drive folders | mkdir NAME, and sessionbridge drive use FOLDER")
		}
		return nil
	case "folders":
		l, err := svc.DriveFolders(ctx)
		if err != nil {
			return err
		}
		if len(l) == 0 {
			fmt.Println("no backup folders yet: sessionbridge drive mkdir NAME")
			return nil
		}
		current := svc.DriveStatus().FolderID
		for _, f := range l {
			mark, note := " ", ""
			if f.ID == current {
				mark = "*"
			}
			if f.Shared {
				note = "  (shared with other people; they see encrypted files)"
			}
			fmt.Printf("%s %s%s\n", mark, f.Name, note)
		}
		return nil
	case "mkdir":
		f, err := svc.CreateDriveFolder(ctx, arg)
		if err != nil {
			return err
		}
		fmt.Printf("created %q in Google Drive; use it with: sessionbridge drive use %q\n", f.Name, f.Name)
		return nil
	case "use":
		l, err := svc.DriveFolders(ctx)
		if err != nil {
			return err
		}
		for _, f := range l {
			if f.ID != arg && !strings.EqualFold(f.Name, arg) {
				continue
			}
			info, err := svc.UseDriveFolder(ctx, f.ID, nil)
			if err != nil {
				return err
			}
			fmt.Printf("backups now go to Google Drive, folder %q (%d stored)\n", f.Name, info.Backups)
			if info.Locked > 0 {
				fmt.Printf("%d of them were made with another passphrase and do not open on this computer\n", info.Locked)
			}
			return nil
		}
		return fmt.Errorf("no backup folder called %q in Google Drive", arg)
	case "passphrase":
		return setPassphrase(svc, generate)
	case "disconnect":
		if err := svc.DisconnectDrive(ctx, everywhere); err != nil {
			return err
		}
		if everywhere {
			fmt.Println("disconnected; your other computers need to connect again too. Backups in Google Drive were kept.")
		} else {
			fmt.Println("disconnected this computer. Backups in Google Drive were kept.")
		}
		return nil
	}
	return errors.New(driveUsage)
}

func setPassphrase(svc *app.Service, generate bool) error {
	had := svc.SecretFlags().HasArchivePassphrase
	var pass string
	if generate {
		if had {
			return errors.New("a backup passphrase is set already: backups made with it would no longer open here. To replace it, run this without --generate and type the new one")
		}
		pass = app.GeneratePassphrase()
	} else {
		var err error
		if pass, err = readPassphrase("Backup passphrase: "); err != nil {
			return err
		}
	}
	if len([]rune(pass)) < app.MinDrivePassphrase {
		return fmt.Errorf("use at least %d characters", app.MinDrivePassphrase)
	}
	if err := svc.UpdateSecrets(nil, nil, &pass); err != nil {
		return err
	}
	if generate {
		fmt.Printf("Your backup passphrase:\n\n  %s\n\nStore it in a password manager and type it on your other computers. Nobody can recover it.\n", pass)
		return nil
	}
	fmt.Println("passphrase saved")
	if had {
		fmt.Println("Backups made with the old passphrase only open with the old one.")
	}
	return nil
}

func readPassphrase(prompt string) (string, error) {
	if term.IsTerminal(os.Stdin.Fd()) {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(os.Stdin.Fd())
		fmt.Fprintln(os.Stderr)
		return strings.TrimSpace(string(b)), err
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if line = strings.TrimSpace(line); line != "" {
		err = nil
	}
	return line, err
}

func orNone(s string) string {
	if s == "" {
		return "(none chosen)"
	}
	return s
}

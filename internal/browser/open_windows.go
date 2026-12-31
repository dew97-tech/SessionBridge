package browser

import "golang.org/x/sys/windows"

// ShellExecute takes the address as one string. "cmd /c start" would cut it at the first "&".
func open(page string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(page)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}

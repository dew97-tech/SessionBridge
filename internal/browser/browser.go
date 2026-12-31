// Package browser opens web pages in the user's own browser.
package browser

import (
	"fmt"
	"net/url"
)

// Open shows an http or https page. It returns once the browser was asked, not once the page loads.
func Open(page string) error {
	u, err := url.Parse(page)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("not a web page address: %q", page)
	}
	return open(u.String())
}

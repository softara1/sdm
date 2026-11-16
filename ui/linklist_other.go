//go:build !windows

package ui

import "errors"

func pickLinkList(save bool) (string, error) {
	return "", errors.New("native file dialogs require Windows")
}

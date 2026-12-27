//go:build !cloud

package config

// Local reports whether the app runs on a developer's machine, where it needs
// no sign-in. It is always false in a cloud build; see cloud.go.
func (e Environment) Local() bool {
	return e == Local
}

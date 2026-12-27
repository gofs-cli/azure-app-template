//go:build cloud

package config

// Local is always false in a cloud build (-tags cloud), so setting ENV=local
// in Azure cannot turn off sign-in.
func (e Environment) Local() bool {
	return false
}

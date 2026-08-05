package domain

// Hasher is the only crypto capability the use case layer needs: turning a
// plaintext identifier into its blind-index form. The concrete AES machinery
// stays in infrastructure/crypto, which satisfies this interface implicitly.
type Hasher interface {
	HashString(s string) string
}

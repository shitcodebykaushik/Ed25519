package ed25519

const (
	PrivateKeySize = 32
	PublicKeySize  = 32
	SignatureSize  = 64
)

type PrivateKey [PrivateKeySize]byte
type PublicKey [PublicKeySize]byte
type Signature [SignatureSize]byte

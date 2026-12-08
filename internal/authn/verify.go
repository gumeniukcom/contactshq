package authn

import (
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

// dummyArgon2Hash is a fixed argon2id encoding used to equalise timing for unknown
// accounts: verifying against it costs exactly one hash, the floor a real attempt pays,
// so response time does not reveal which accounts exist. It validates nothing.
//
// Reproducible: argon2.IDKey("parity-check", sha256("contactshq-authn-dummy-salt")[:16],
// t=1, m=64*1024, p=4, len=32).
const dummyArgon2Hash = "$argon2id$v=19$m=65536,t=1,p=4$5Ktnc5px6ppikWXb51xJNw$dlpkCFlEKzI61VbMpY3J5uztO6K5C6/wh6myQLpaQNY"

// VerifyArgon2id checks a password against an encoded argon2id hash.
//
// It is exported so other packages can assert that a hash they write is one
// authentication will accept. That matters because this is a second, independent
// implementation — service has its own verifyPassword, and the two read the encoded
// parameters differently (this one derives the key length from the stored hash, the
// other takes it from a constant). service cannot import authn, which is why the
// duplication exists at all; a hash accepted by only one of them would let a user log
// in over HTTP but not sync, or the reverse.
func VerifyArgon2id(password, encodedHash string) bool {
	const prefix = "$argon2id$v=19$"
	if !strings.HasPrefix(encodedHash, prefix) {
		return false
	}

	rest := encodedHash[len(prefix):]

	// Parse m=65536,t=1,p=4$salt$hash
	paramEnd := strings.Index(rest, "$")
	if paramEnd < 0 {
		return false
	}
	params := rest[:paramEnd]
	rest = rest[paramEnd+1:]

	var memory, time uint32
	var threads uint8
	for _, part := range strings.Split(params, ",") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		val := parseUint(kv[1])
		switch kv[0] {
		case "m":
			memory = uint32(val)
		case "t":
			time = uint32(val)
		case "p":
			threads = uint8(val)
		}
	}

	saltEnd := strings.Index(rest, "$")
	if saltEnd < 0 {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(rest[:saltEnd])
	if err != nil {
		return false
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(rest[saltEnd+1:])
	if err != nil {
		return false
	}

	computedHash := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(expectedHash)))

	if len(expectedHash) != len(computedHash) {
		return false
	}
	result := byte(0)
	for i := range expectedHash {
		result |= expectedHash[i] ^ computedHash[i]
	}
	return result == 0
}

func parseUint(s string) uint64 {
	var n uint64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + uint64(c-'0')
		}
	}
	return n
}

/*
 * MinIO Cloud Storage, (C) 2018 MinIO, Inc.
 * Modifications and additions (C) 2025-2026 soulteary, https://github.com/openstor/openstor
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

package admin

import (
	"bytes"
	"errors"
	"io"
	"math"
	"sync/atomic"

	"github.com/secure-io/sio-go"
	"github.com/secure-io/sio-go/sioutil"
	"golang.org/x/crypto/argon2"
)

type keyDeriver struct {
	fn func([]byte, []byte, []byte, []byte, uint32) []byte
}

var idKey atomic.Pointer[keyDeriver]

func init() {
	idKey.Store(&keyDeriver{fn: argon2IDKey})
}

func argon2IDKey(password, salt, _, _ []byte, keyLen uint32) []byte {
	return argon2.IDKey(password, salt, 1, 64*1024, 4, keyLen)
}

// SetIDKeyForTesting overrides the package-level Argon2id key derivation
// function. It is intended only for test binaries: the default Argon2id
// parameters (1 iteration, 64 MiB, 4 threads) are deliberately expensive and
// slow under -race, so tests that repeatedly call EncryptData/DecryptData in
// one process may inject a deterministic test-only deriver defined in their
// own _test.go files. Production callers must never override it. Passing nil
// panics immediately. The returned restore function restores the previous
// deriver only while this override is still active and may be called more
// than once safely.
func SetIDKeyForTesting(fn func([]byte, []byte, []byte, []byte, uint32) []byte) (restore func()) {
	if fn == nil {
		panic("admin: SetIDKeyForTesting called with nil key derivation function")
	}
	prev := idKey.Load()
	cur := &keyDeriver{fn: fn}
	idKey.Store(cur)
	return func() {
		idKey.CompareAndSwap(cur, prev)
	}
}

// EncryptData encrypts the data with an unique key
// derived from password using the Argon2id PBKDF.
//
// The returned ciphertext data consists of:
//
//	salt | AEAD ID | nonce | encrypted data
//	 32      1         8      ~ len(data)
func EncryptData(password string, data []byte) ([]byte, error) {
	salt := sioutil.MustRandom(32)

	// Derive an unique 256 bit key from the password and the random salt.
	key := idKey.Load().fn([]byte(password), salt, nil, nil, 32)

	var (
		id     byte
		err    error
		stream *sio.Stream
	)
	if useAES() { // Only use AES-GCM if we can use an optimized implementation
		id = aesGcm
		stream, err = sio.AES_256_GCM.Stream(key)
	} else {
		id = c20p1305
		stream, err = sio.ChaCha20Poly1305.Stream(key)
	}
	if err != nil {
		return nil, err
	}
	nonce := sioutil.MustRandom(stream.NonceSize())

	// ciphertext = salt || AEAD ID | nonce | encrypted data
	payloadLen := int64(len(data))
	overhead := stream.Overhead(payloadLen)
	prefixLen := int64(len(salt) + 1 + len(nonce))
	if overhead < 0 || payloadLen > math.MaxInt64-prefixLen || prefixLen+payloadLen > math.MaxInt64-overhead {
		return nil, errors.New("madmin: encrypted data too large")
	}
	cLen := prefixLen + payloadLen + overhead
	if cLen < 0 || cLen > int64(math.MaxInt) {
		return nil, errors.New("madmin: encrypted data too large")
	}
	ciphertext := bytes.NewBuffer(make([]byte, 0, int(cLen))) // pre-alloc correct length

	// Prefix the ciphertext with salt, AEAD ID and nonce
	ciphertext.Write(salt)
	ciphertext.WriteByte(id)
	ciphertext.Write(nonce)

	w := stream.EncryptWriter(ciphertext, nonce, nil)
	if _, err = w.Write(data); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return ciphertext.Bytes(), nil
}

// ErrMaliciousData indicates that the stream cannot be
// decrypted by provided credentials.
var ErrMaliciousData = sio.NotAuthentic

// DecryptData decrypts the data with the key derived
// from the salt (part of data) and the password using
// the PBKDF used in EncryptData. DecryptData returns
// the decrypted plaintext on success.
//
// The data must be a valid ciphertext produced by
// EncryptData. Otherwise, the decryption will fail.
func DecryptData(password string, data io.Reader) ([]byte, error) {
	var (
		salt  [32]byte
		id    [1]byte
		nonce [8]byte // This depends on the AEAD but both used ciphers have the same nonce length.
	)

	if _, err := io.ReadFull(data, salt[:]); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(data, id[:]); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(data, nonce[:]); err != nil {
		return nil, err
	}

	key := idKey.Load().fn([]byte(password), salt[:], nil, nil, 32)
	var (
		err    error
		stream *sio.Stream
	)
	switch id[0] {
	case aesGcm:
		stream, err = sio.AES_256_GCM.Stream(key)
	case c20p1305:
		stream, err = sio.ChaCha20Poly1305.Stream(key)
	default:
		err = errors.New("madmin: invalid AEAD algorithm ID")
	}
	if err != nil {
		return nil, err
	}

	enBytes, err := io.ReadAll(stream.DecryptReader(data, nonce[:], nil))
	if err != nil {
		if err == sio.NotAuthentic {
			return enBytes, ErrMaliciousData
		}
	}
	return enBytes, err
}

const (
	aesGcm   = 0x00
	c20p1305 = 0x01
)

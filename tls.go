package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

func serialNumber() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}
func secureConfig(dir string, ips []net.IP) (*tls.Config, string, string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, "", "", err
	}
	state := filepath.Join(dir, "authority.dat")
	raw, err := os.ReadFile(state)
	if os.IsNotExist(err) {
		key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return nil, "", "", e
		}
		serial, e := serialNumber()
		if e != nil {
			return nil, "", "", e
		}
		now := time.Now()
		ca := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "AirLink Local Authority " + secret(4)}, NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(3, 0, 0), IsCA: true, BasicConstraintsValid: true, MaxPathLen: 0, MaxPathLenZero: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
		cert, e := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
		if e != nil {
			return nil, "", "", e
		}
		der, e := x509.MarshalECPrivateKey(key)
		if e != nil {
			return nil, "", "", e
		}
		plain := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})...)
		raw, e = protectAuthority(plain, false)
		if e != nil {
			return nil, "", "", e
		}
		f, e := os.OpenFile(state, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return nil, "", "", e
		}
		_, e = f.Write(raw)
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return nil, "", "", e
		}
	} else if err != nil {
		return nil, "", "", err
	}
	plain, err := protectAuthority(raw, true)
	if err != nil {
		return nil, "", "", err
	}
	cb, rest := pem.Decode(plain)
	kb, _ := pem.Decode(rest)
	if cb == nil || kb == nil {
		return nil, "", "", errors.New("invalid authority state")
	}
	ca, err := x509.ParseCertificate(cb.Bytes)
	if err != nil {
		return nil, "", "", err
	}
	rootKey, err := x509.ParseECPrivateKey(kb.Bytes)
	if err != nil {
		return nil, "", "", err
	}
	pub, ok := ca.PublicKey.(*ecdsa.PublicKey)
	if !ok || !pub.Equal(&rootKey.PublicKey) || !ca.IsCA || time.Now().Add(91*24*time.Hour).After(ca.NotAfter) {
		return nil, "", "", errors.New("invalid or expiring AirLink authority; remove old trust before resetting")
	}
	certPath := filepath.Join(dir, "AirLink-Trust.cer")
	if err = os.WriteFile(certPath, cb.Bytes, 0644); err != nil {
		return nil, "", "", err
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, "", "", err
	}
	serial, err := serialNumber()
	if err != nil {
		return nil, "", "", err
	}
	now := time.Now()
	leaf := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "AirLink local server"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(90 * 24 * time.Hour), IPAddresses: ips, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, rootKey)
	if err != nil {
		return nil, "", "", err
	}
	// HTTP/1.1 only: our WebSocket upgrade uses Hijacker, not HTTP/2.
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: leafKey}}}
	hash := sha256.Sum256(cb.Bytes)
	if err = writeTrustProfile(dir, cb.Bytes, hash[:]); err != nil {
		return nil, "", "", err
	}
	return cfg, certPath, hex.EncodeToString(hash[:]), nil
}
func authorityDir() (string, error) {
	d, e := os.UserConfigDir()
	if e != nil {
		return "", fmt.Errorf("locate private configuration: %w", e)
	}
	return filepath.Join(d, "AirLink", "security"), nil
}

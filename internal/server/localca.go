package server

// Home-network HTTPS: a certificate authority made on this computer signs the server's certificate. The tablet
// trusts it after installing a profile (iPad) or the certificate (Android); collectors pin it by fingerprint.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func tlsDir() string           { return filepath.Join(ConfigDir(), "tls") }
func caCertPath() string       { return filepath.Join(tlsDir(), "ca.pem") }
func caKeyPath() string        { return filepath.Join(tlsDir(), "ca-key.pem") }
func ServerCertPath() string   { return filepath.Join(tlsDir(), "server.pem") }
func serverKeyPath() string    { return filepath.Join(tlsDir(), "server-key.pem") }
func serial() *big.Int         { n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120)); return n }
func writeKey(p string, k *ecdsa.PrivateKey) error {
	der, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return err
	}
	return os.WriteFile(p, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), 0o600)
}

func readCert(p string) (*x509.Certificate, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("certificado ilegível")
	}
	return x509.ParseCertificate(blk.Bytes)
}

func readKey(p string) (*ecdsa.PrivateKey, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("chave ilegível")
	}
	return x509.ParseECPrivateKey(blk.Bytes)
}

// CAPEM returns the local certificate authority (public part), or "" when there is none.
func CAPEM() string {
	b, err := os.ReadFile(caCertPath())
	if err != nil {
		return ""
	}
	return string(b)
}

// CAFingerprint is the SHA-256 of the authority's certificate, as hex.
func CAFingerprint() string {
	c, err := readCert(caCertPath())
	if err != nil {
		return ""
	}
	s := sha256.Sum256(c.Raw)
	return hex.EncodeToString(s[:])
}

// EnsureLocalTLS makes the authority once and (re)makes the server certificate when its names change or it is
// close to expiring. iOS accepts server certificates valid for at most 825 days.
func EnsureLocalTLS(hosts []string, ips []net.IP) error {
	if err := os.MkdirAll(tlsDir(), 0o700); err != nil {
		return err
	}
	ca, caErr := readCert(caCertPath())
	caKey, keyErr := readKey(caKeyPath())
	if caErr != nil || keyErr != nil {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return err
		}
		host, _ := os.Hostname()
		tpl := &x509.Certificate{
			SerialNumber: serial(), Subject: pkix.Name{CommonName: "Mirante (rede de casa) " + strings.TrimSuffix(host, ".local"), Organization: []string{"Mirante"}},
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0),
			IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true,
			KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		}
		der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &k.PublicKey, k)
		if err != nil {
			return err
		}
		if err := writeKey(caKeyPath(), k); err != nil {
			return err
		}
		if err := os.WriteFile(caCertPath(), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
			return err
		}
		ca, _ = x509.ParseCertificate(der)
		caKey = k
		_ = os.Remove(ServerCertPath())
	}
	if cur, err := readCert(ServerCertPath()); err == nil && time.Until(cur.NotAfter) > 30*24*time.Hour &&
		sameNames(cur, hosts, ips) && cur.CheckSignatureFrom(ca) == nil {
		return nil
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	cn := "mirante"
	if len(hosts) > 0 {
		cn = hosts[0]
	}
	tpl := &x509.Certificate{
		SerialNumber: serial(), Subject: pkix.Name{CommonName: cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(0, 0, 800),
		DNSNames: hosts, IPAddresses: ips,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, ca, &k.PublicKey, caKey)
	if err != nil {
		return err
	}
	if err := writeKey(serverKeyPath(), k); err != nil {
		return err
	}
	chain := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw})...)
	return os.WriteFile(ServerCertPath(), chain, 0o644)
}

func sameNames(c *x509.Certificate, hosts []string, ips []net.IP) bool {
	if !slices.Equal(c.DNSNames, hosts) || len(c.IPAddresses) != len(ips) {
		return false
	}
	for i := range ips {
		if !c.IPAddresses[i].Equal(ips[i]) {
			return false
		}
	}
	return true
}

// MobileConfig is an iOS/iPadOS profile that installs the authority. After installing it, the person still turns
// on full trust in Ajustes → Geral → Sobre → Ajustes de Confiança de Certificados.
func MobileConfig() ([]byte, error) {
	c, err := readCert(caCertPath())
	if err != nil {
		return nil, errors.New("ainda não há certificado da rede de casa")
	}
	u1, u2 := uuid(), uuid()
	return []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>PayloadContent</key>
  <array>
    <dict>
      <key>PayloadCertificateFileName</key><string>mirante-ca.cer</string>
      <key>PayloadContent</key><data>%s</data>
      <key>PayloadDescription</key><string>Certificado do Mirante na rede de casa</string>
      <key>PayloadDisplayName</key><string>%s</string>
      <key>PayloadIdentifier</key><string>com.mirante.ca.%s</string>
      <key>PayloadType</key><string>com.apple.security.root</string>
      <key>PayloadUUID</key><string>%s</string>
      <key>PayloadVersion</key><integer>1</integer>
    </dict>
  </array>
  <key>PayloadDescription</key><string>Permite abrir o painel do Mirante com HTTPS na rede de casa.</string>
  <key>PayloadDisplayName</key><string>Mirante (rede de casa)</string>
  <key>PayloadIdentifier</key><string>com.mirante.profile.%s</string>
  <key>PayloadRemovalDisallowed</key><false/>
  <key>PayloadType</key><string>Configuration</string>
  <key>PayloadUUID</key><string>%s</string>
  <key>PayloadVersion</key><integer>1</integer>
</dict>
</plist>
`, base64.StdEncoding.EncodeToString(c.Raw), xmlEscape(c.Subject.CommonName), u1, u1, u2, u2)), nil
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]))
}

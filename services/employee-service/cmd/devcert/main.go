// Command devcert creates a local-only employee server certificate from the
// development CA created by auth-service. Do not use it in production.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if err := createCertificate(); err != nil {
		fmt.Fprintln(os.Stderr, "create employee development certificate:", err)
		os.Exit(1)
	}
	fmt.Println("Created employee server and auth client certificates in certs/")
}

func createCertificate() error {
	certPath := envOrDefault("EMPLOYEE_DEV_CA_CERT_FILE", `..\auth-service\certs\ca.crt`)
	keyPath := envOrDefault("EMPLOYEE_DEV_CA_KEY_FILE", `..\auth-service\certs\ca.key`)
	caPEM, err := os.ReadFile(certPath)
	if err != nil {
		return fmt.Errorf("read development CA certificate: %w", err)
	}
	caBlock, _ := pem.Decode(caPEM)
	if caBlock == nil || caBlock.Type != "CERTIFICATE" {
		return errors.New("development CA certificate is not valid PEM")
	}
	caCertificate, err := x509.ParseCertificate(caBlock.Bytes)
	if err != nil {
		return err
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return fmt.Errorf("read development CA private key: %w", err)
	}
	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return errors.New("development CA private key is not valid PEM")
	}
	parsedKey, err := x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	if err != nil {
		return err
	}
	caKey, ok := parsedKey.(*ecdsa.PrivateKey)
	if !ok {
		return errors.New("development CA private key must be ECDSA")
	}

	certDir := "certs"
	certOutput := filepath.Join(certDir, "employee-server.crt")
	keyOutput := filepath.Join(certDir, "employee-server.key")
	authCertOutput := filepath.Join(certDir, "employee-auth-client.crt")
	authKeyOutput := filepath.Join(certDir, "employee-auth-client.key")
	if err := os.MkdirAll(certDir, 0700); err != nil {
		return err
	}
	now := time.Now()
	serverExists, err := pairExists(certOutput, keyOutput)
	if err != nil {
		return err
	}
	if !serverExists {
		serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return err
		}
		serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		if err != nil {
			return err
		}
		template := &x509.Certificate{
			SerialNumber: serial, Subject: pkix.Name{CommonName: "employee-service.rentix.internal"},
			DNSNames:    []string{"localhost", "employee-service.rentix.internal"},
			IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, NotBefore: now.Add(-5 * time.Minute),
			NotAfter: now.AddDate(0, 3, 0), KeyUsage: x509.KeyUsageDigitalSignature,
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true,
		}
		der, err := x509.CreateCertificate(rand.Reader, template, caCertificate, &serverKey.PublicKey, caKey)
		if err != nil {
			return err
		}
		keyDER, err := x509.MarshalPKCS8PrivateKey(serverKey)
		if err != nil {
			return err
		}
		if err := writePEM(certOutput, "CERTIFICATE", der); err != nil {
			return err
		}
		if err := writePEM(keyOutput, "PRIVATE KEY", keyDER); err != nil {
			return err
		}
	}

	clientExists, err := pairExists(authCertOutput, authKeyOutput)
	if err != nil {
		return err
	}
	if !clientExists {
		clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return err
		}
		clientSerial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		if err != nil {
			return err
		}
		clientTemplate := &x509.Certificate{
			SerialNumber: clientSerial, Subject: pkix.Name{CommonName: "employee-service.rentix.internal"},
			DNSNames: []string{"employee-service.rentix.internal"}, NotBefore: now.Add(-5 * time.Minute),
			NotAfter: now.AddDate(0, 3, 0), KeyUsage: x509.KeyUsageDigitalSignature,
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, BasicConstraintsValid: true,
		}
		clientDER, err := x509.CreateCertificate(rand.Reader, clientTemplate, caCertificate, &clientKey.PublicKey, caKey)
		if err != nil {
			return err
		}
		clientKeyDER, err := x509.MarshalPKCS8PrivateKey(clientKey)
		if err != nil {
			return err
		}
		if err := writePEM(authCertOutput, "CERTIFICATE", clientDER); err != nil {
			return err
		}
		if err := writePEM(authKeyOutput, "PRIVATE KEY", clientKeyDER); err != nil {
			return err
		}
	}
	return nil
}

func pairExists(certPath, keyPath string) (bool, error) {
	_, certErr := os.Stat(certPath)
	_, keyErr := os.Stat(keyPath)
	certExists, keyExists := certErr == nil, keyErr == nil
	if certErr != nil && !os.IsNotExist(certErr) {
		return false, certErr
	}
	if keyErr != nil && !os.IsNotExist(keyErr) {
		return false, keyErr
	}
	if certExists != keyExists {
		return false, fmt.Errorf("certificate and key must either both exist or both be absent: %s, %s", certPath, keyPath)
	}
	return certExists, nil
}

func writePEM(path, blockType string, der []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	return pem.Encode(file, &pem.Block{Type: blockType, Bytes: der})
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

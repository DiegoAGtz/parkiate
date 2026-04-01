package main

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const keyID = "dev-key-1"

func main() {
	sub := flag.String("sub", "", "Subject (external_auth_id), e.g. seed-diego-001")
	email := flag.String("email", "", "Email claim")
	name := flag.String("name", "", "Name claim")
	exp := flag.Duration("exp", 24*time.Hour, "Token expiration duration")
	serveJWKS := flag.Bool("serve-jwks", false, "Start a local JWKS server on :9090")
	roles := flag.String("roles", "driver", "Comma-separated realm roles (e.g. driver,admin)")
	flag.Parse()

	testdataDir := findTestdataDir()

	if *serveJWKS {
		serveJWKSFile(testdataDir)
		return
	}

	if *sub == "" {
		fmt.Fprintln(os.Stderr, "Usage: devtoken --sub <external_auth_id> [--email <email>] [--name <name>] [--roles <roles>] [--exp <duration>]")
		fmt.Fprintln(os.Stderr, "       devtoken --serve-jwks")
		fmt.Fprintln(os.Stderr, "\nExamples:")
		fmt.Fprintln(os.Stderr, "  devtoken --sub seed-diego-001 --name 'Diego Aguilar' --email diego@parkiate.com --roles driver")
		fmt.Fprintln(os.Stderr, "  devtoken --sub admin-001 --roles admin,driver")
		fmt.Fprintln(os.Stderr, "  devtoken --serve-jwks")
		os.Exit(1)
	}

	privateKey := loadPrivateKey(filepath.Join(testdataDir, "dev_private.pem"))

	claims := jwt.MapClaims{
		"sub": *sub,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(*exp).Unix(),
	}
	if *email != "" {
		claims["email"] = *email
	}
	if *name != "" {
		claims["name"] = *name
	}
	if *roles != "" {
		roleList := strings.Split(*roles, ",")
		claims["realm_access"] = map[string]interface{}{
			"roles": roleList,
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyID

	signed, err := token.SignedString(privateKey)
	if err != nil {
		log.Fatalf("Failed to sign token: %v", err)
	}

	fmt.Println(signed)
}

func loadPrivateKey(path string) *rsa.PrivateKey {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read private key %s: %v", path, err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		log.Fatalf("Failed to decode PEM block from %s", path)
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		log.Fatalf("Failed to parse private key: %v", err)
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		log.Fatalf("Key is not RSA")
	}
	return rsaKey
}

func serveJWKSFile(testdataDir string) {
	jwksPath := filepath.Join(testdataDir, "dev_jwks.json")
	if _, err := os.Stat(jwksPath); err != nil {
		log.Fatalf("JWKS file not found at %s: %v", jwksPath, err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, jwksPath)
	})

	fmt.Println("Serving JWKS at http://localhost:9090/.well-known/jwks.json")
	fmt.Println("Press Ctrl+C to stop")
	if err := http.ListenAndServe(":9090", mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// findTestdataDir locates the testdata directory relative to this source file
// or falls back to the current working directory.
func findTestdataDir() string {
	// Try relative to the source file (works with `go run`)
	_, thisFile, _, ok := runtime.Caller(0)
	if ok {
		candidate := filepath.Join(filepath.Dir(thisFile), "..", "..", "testdata")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	// Fallback: relative to cwd
	return "testdata"
}

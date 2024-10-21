package main

// import (
// 	"crypto/tls"
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"os"
// 	"time"
// )

// func tlsSecurity() {
// 	tlsConfig := &tls.Config{
// 		MinVersion:               tls.VersionTLS12,
// 		PreferServerCipherSuites: true,
// 		CipherSuites: []uint16{
// 			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
// 			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
// 			tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
// 		},
// 	}

// 	errorLogger := log.New(os.Stderr, "", 0)

// 	devNull, err := os.Open(os.DevNull)
// 	if err != nil {
// 		fmt.Println("Failed to open os.DevNull:", err)
// 		return
// 	}
// 	defer devNull.Close()

// 	errorLogger.SetOutput(devNull)

// 	server := &http.Server{
// 		Addr:         ":443",
// 		TLSConfig:    tlsConfig,
// 		ErrorLog:     errorLogger,
// 		ReadTimeout:  10 * time.Second,
// 		WriteTimeout: 10 * time.Second,
// 		IdleTimeout:  60 * time.Second,
// 	}

// 	err = server.ListenAndServeTLS("server.crt", "server.key")
// 	if err != nil {
// 		fmt.Println("Failed to start server:", err)
// 	}
// }

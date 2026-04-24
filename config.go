package main

// FAKE SECRETS - for testing secret scanners
var Config = map[string]string{
	"AZURE_CLIENT_SECRET":    "7~abc~DEFghijklmnopqrstuvwxyz1234567890",
	"REDIS_PASSWORD":         "r3d1s_sup3r_s3cr3t_p@ssw0rd",
	"PRIVATE_KEY":            "-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEA0Z3VS5JJcds3xfn/ygWyF8PbnGcY5unA67hq\n-----END RSA PRIVATE KEY-----",
	"TWILIO_AUTH_TOKEN":      "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4",
	"DATADOG_API_KEY":        "abcdef1234567890abcdef1234567890",
}

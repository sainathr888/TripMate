package main

import "testing"

func TestLoadConfig(t *testing.T) {
	t.Parallel()
	env := map[string]string{}
	if _, err := loadConfig(func(k string) string { return env[k] }); err == nil {
		t.Fatal("missing database url must fail")
	}
	env["TRIPMATE_DATABASE_URL"] = "postgres://x"
	cfg, err := loadConfig(func(k string) string { return env[k] })
	if err != nil || cfg.httpAddr != ":8080" {
		t.Fatalf("got %+v %v", cfg, err)
	}
}

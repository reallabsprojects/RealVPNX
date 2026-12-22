package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var directClient = &http.Client{Transport: &http.Transport{Proxy: nil, ResponseHeaderTimeout: 25 * time.Second}, Timeout: 120 * time.Second}

func fetch(u string, max int64) ([]byte, error) {
	r, e := directClient.Get(u)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, max+1))
	if int64(len(b)) > max {
		return nil, errors.New("download too large")
	}
	return b, e
}
func installCore(dir string) error {
	b, e := fetch("https://api.github.com/repos/XTLS/Xray-core/releases/latest", 4<<20)
	if e != nil {
		return e
	}
	var release struct {
		Assets []struct {
			Name                 string
			Browser_download_url string
			Digest               string
		}
	}
	if e = json.Unmarshal(b, &release); e != nil {
		return e
	}
	var link, digest, side string
	for _, a := range release.Assets {
		if a.Name == "Xray-windows-64.zip" {
			link = a.Browser_download_url
			digest = strings.TrimPrefix(a.Digest, "sha256:")
		}
		if a.Name == "Xray-windows-64.zip.dgst" {
			side = a.Browser_download_url
		}
	}
	if link == "" {
		return errors.New("official Windows asset not found")
	}
	if len(digest) != 64 && side != "" {
		b, e = fetch(side, 64<<10)
		if e != nil {
			return e
		}
		for _, line := range strings.Split(string(b), "\n") {
			if strings.Contains(strings.ToUpper(line), "SHA256") || strings.Contains(strings.ToUpper(line), "SHA2-256") {
				for _, w := range strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '=' || r == '\r' || r == '\t' }) {
					if len(w) == 64 {
						if _, e := hex.DecodeString(w); e == nil {
							digest = w
						}
					}
				}
			}
		}
	}
	if len(digest) != 64 {
		return errors.New("official SHA-256 unavailable; download manually")
	}
	b, e = fetch(link, 150<<20)
	if e != nil {
		return e
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(b))
	if !strings.EqualFold(sum, digest) {
		return errors.New("SHA-256 verification failed")
	}
	tmp, e := os.CreateTemp(dir, "core-*.zip")
	if e != nil {
		return e
	}
	name := tmp.Name()
	defer os.Remove(name)
	_, e = tmp.Write(b)
	tmp.Close()
	if e != nil {
		return e
	}
	return extractCore(dir, name)
}
func extractCore(dir, file string) error {
	z, e := zip.OpenReader(file)
	if e != nil {
		return e
	}
	defer z.Close()
	stage, e := os.MkdirTemp(dir, "stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(stage)
	found := false
	for _, f := range z.File {
		n := strings.ToLower(filepath.Base(f.Name))
		if n != "xray.exe" && n != "geoip.dat" && n != "geosite.dat" && n != "license" && n != "license.txt" && n != "readme.md" {
			continue
		}
		if f.UncompressedSize64 > 150<<20 {
			return errors.New("archive member too large")
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		out, e := os.Create(filepath.Join(stage, n))
		if e != nil {
			r.Close()
			return e
		}
		_, e = io.Copy(out, io.LimitReader(r, 150<<20+1))
		r.Close()
		out.Close()
		if e != nil {
			return e
		}
		if n == "xray.exe" {
			found = true
		}
	}
	if !found {
		return errors.New("xray.exe missing in archive")
	}
	target := filepath.Join(dir, "core")
	old := target + ".old"
	os.RemoveAll(old)
	if _, e := os.Stat(target); e == nil {
		if e = os.Rename(target, old); e != nil {
			return e
		}
	}
	if e = os.Rename(stage, target); e != nil {
		os.Rename(old, target)
		return e
	}
	os.RemoveAll(old)
	return nil
}

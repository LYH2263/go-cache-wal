package cachewal_test
import ("testing"; "github.com/LYH2263/go-cache-wal/internal/cachewal")
func TestKeyNotAliased(t *testing.T) {
	c := cachewal.New()
	k := []byte("key")
	c.Put(k, []byte("v"))
	k[0] = 'K'
	if c.Get("key") != "v" { t.Fatal("lost") }
}

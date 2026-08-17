package cachewal
type slot struct { k []byte; v string }
type Cache struct { slots []slot }
func New() *Cache { return &Cache{} }
func (c *Cache) Put(key, val []byte) {
	c.slots = append(c.slots, slot{k: append([]byte(nil), key...), v: string(val)})
}
func (c *Cache) Get(key string) string {
	for _, s := range c.slots {
		if string(s.k) == key { return s.v }
	}
	return ""
}

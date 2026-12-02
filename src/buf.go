package main

import "sync"

type bytePool struct {
	pool sync.Pool
}

func (b *bytePool) Get() []byte {
	v := b.pool.Get()
	if v != nil {
		return *v.(*[]byte)
	}

	return make([]byte, 32 * 1024)
}

func (b *bytePool) Put(buf []byte) {
	if cap(buf) != 32 * 1024 {
		return
	}

	buf = buf[:cap(buf)]
	b.pool.Put(&buf)
}
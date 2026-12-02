package gateway

import (
	sync "sync"
)

const SseScannerBuf64KSize = 64 * 1024

type SseScannerBuf64K [SseScannerBuf64KSize]byte

var sseScannerBuf64KPool = sync.Pool{
	New: func() any {
		return new(SseScannerBuf64K)
	},
}

func GetSSEScannerBuf64K() *SseScannerBuf64K {
	v := sseScannerBuf64KPool.Get()
	buf, ok := v.(*SseScannerBuf64K)
	if !ok || buf == nil {
		return new(SseScannerBuf64K)
	}
	return buf
}

func PutSSEScannerBuf64K(buf *SseScannerBuf64K) {
	if buf == nil {
		return
	}
	sseScannerBuf64KPool.Put(buf)
}

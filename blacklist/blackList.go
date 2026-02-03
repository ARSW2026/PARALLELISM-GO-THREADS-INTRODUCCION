package blacklist

import "time"

type BlackList struct {
	ips map[string]struct{}
}

func NewBlackList(ips []string) *BlackList {
	m := make(map[string]struct{}, len(ips))
	for _, ip := range ips {
		m[ip] = struct{}{}
	}
	return &BlackList{ips: m}
}

func (bl *BlackList) IsInBlackList(ip string) bool {
	_, ok := bl.ips[ip]
	time.Sleep(1 * time.Millisecond)

	return ok
}

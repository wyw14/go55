package rollout

func Bucket(hash int64, buckets int64) int64 {
	u := uint64(hash)
	if hash < 0 {
		u = uint64(-(hash + 1)) + 1
	}
	return int64(u % uint64(buckets))
}
func Enabled(hash int64, percent int64) bool { return Bucket(hash, 100) < percent }

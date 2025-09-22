package vault

type SecretData struct {
	Path string
	Data map[string][]byte
}

type SyncResult struct {
	Success   bool
	Error     error
	Timestamp string
	KeyCount  int
}

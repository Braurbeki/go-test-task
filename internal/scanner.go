package scanner

// FileMeta holds metadata for a discovered file entry.
type FileMeta struct {
	Root string
	Path string
	Size int64
}

// Scanner indexes file metadata for a single root directory.
type Scanner struct {
	events chan FileMeta
	root   string
}

var globalScanner *Scanner

// NewScanner allocates a Scanner and registers it as the active callback target.
func NewScanner() *Scanner {
	s := &Scanner{
		events: make(chan FileMeta, 128),
	}
	globalScanner = s
	cInitCallbacks()
	return s
}

// Start begins scanning root and indexes the results.
func (s *Scanner) Start(root string) {
	s.root = root
	cStartScan(root)
}

func (s *Scanner) Stop() {
	close(s.events)
	cStopScan(s.root)
}


func (s *Scanner) Wait() {
}

func (s *Scanner) Get(path string) (FileMeta, bool) {
	return FileMeta{}, false
}

func (s *Scanner) List() []FileMeta {
	return nil
}

func (s *Scanner) FileCount() int {
	return 0
}

func (s *Scanner) Pause() {}

func (s *Scanner) Unpause() {}

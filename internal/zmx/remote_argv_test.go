package zmx

import (
	"fmt"
	"strings"
	"testing"
)

// TestRemoteHistoryArgv pins the ssh argv shape: everything after the host
// must be ONE sh -lc element, args shell-quoted inside. Extra bare ssh
// elements are space-joined into the remote command by ssh itself, so argv
// drift silently changes the remote invocation (name ended up as $0/$1 of sh).
func TestRemoteHistoryArgv(t *testing.T) {
	want := []string{
		"-o", "ConnectTimeout=3",
		"-o", "BatchMode=yes",
		"darkwing",
		"sh", "-lc",
		"zmx history 'ai-20261203-125240-8760' '--vt'",
	}
	got := RemoteZmxArgv("darkwing", "history", "ai-20261203-125240-8760", "--vt")
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("argv drift:\n got %q\nwant %q", got, want)
	}
	// single-quote escaping inside args: o'brien -> 'o'\''brien'
	esc := RemoteZmxArgv("h", "history", "o'brien")
	if !strings.HasSuffix(esc[len(esc)-1], `'o'\''brien'`) {
		t.Fatalf("quote escaping broken: %q", esc[len(esc)-1])
	}
}

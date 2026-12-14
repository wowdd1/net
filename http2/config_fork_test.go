package http2

import "testing"

// TestTransportWindowSettingsOverride checks that a standalone Transport
// (t1 == nil) with MaxUploadBufferPerStream/MaxUploadBufferPerConnection set
// advertises those values instead of the x/net defaults, so a DialTLSContext
// client can present a byte-exact Chrome frame shape.
func TestTransportWindowSettingsOverride(t *testing.T) {
	tr := &Transport{
		MaxUploadBufferPerStream:     6291456,
		MaxUploadBufferPerConnection: 15663105,
	}
	conf := configFromTransport(tr)
	if conf.MaxUploadBufferPerStream != 6291456 {
		t.Fatalf("stream window = %d, want 6291456", conf.MaxUploadBufferPerStream)
	}
	if conf.MaxUploadBufferPerConnection != 15663105 {
		t.Fatalf("conn window = %d, want 15663105", conf.MaxUploadBufferPerConnection)
	}
	// Zero values keep the defaults.
	def := configFromTransport(&Transport{})
	if def.MaxUploadBufferPerStream != transportDefaultStreamFlow {
		t.Fatalf("default stream window = %d, want %d", def.MaxUploadBufferPerStream, transportDefaultStreamFlow)
	}
	if def.MaxUploadBufferPerConnection != transportDefaultConnFlow {
		t.Fatalf("default conn window = %d, want %d", def.MaxUploadBufferPerConnection, transportDefaultConnFlow)
	}
}

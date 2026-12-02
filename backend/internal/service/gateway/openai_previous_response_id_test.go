package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	testing "testing"
)

func TestClassifyOpenAIPreviousResponseIDKind(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{name: "empty", id: " ", want: svc_gateway.OpenAIPreviousResponseIDKindEmpty},
		{name: "response_id", id: "resp_0906a621bc423a8d0169a108637ef88197b74b0e2f37ba358f", want: svc_gateway.OpenAIPreviousResponseIDKindResponseID},
		{name: "message_id", id: "msg_123456", want: svc_gateway.OpenAIPreviousResponseIDKindMessageID},
		{name: "item_id", id: "item_abcdef", want: svc_gateway.OpenAIPreviousResponseIDKindMessageID},
		{name: "unknown", id: "foo_123456", want: svc_gateway.OpenAIPreviousResponseIDKindUnknown},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := svc_gateway.ClassifyOpenAIPreviousResponseIDKind(tc.id); got != tc.want {
				t.Fatalf("ClassifyOpenAIPreviousResponseIDKind(%q)=%q want=%q", tc.id, got, tc.want)
			}
		})
	}
}

func TestIsOpenAIPreviousResponseIDLikelyMessageID(t *testing.T) {
	if !svc_gateway.IsOpenAIPreviousResponseIDLikelyMessageID("msg_123") {
		t.Fatal("expected msg_123 to be identified as message id")
	}
	if svc_gateway.IsOpenAIPreviousResponseIDLikelyMessageID("resp_123") {
		t.Fatal("expected resp_123 not to be identified as message id")
	}
}

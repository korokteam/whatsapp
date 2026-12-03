package connector

import (
	"testing"

	"gopkg.in/yaml.v3"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/bridgeconfig"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/bridgev2/networkid"
	"maunium.net/go/mautrix/event"
)

func TestIsRelayedSticker(t *testing.T) {
	message := func(raw map[string]any, origSender *bridgev2.OrigSender) *bridgev2.MatrixMessage {
		return &bridgev2.MatrixMessage{MatrixEventBase: bridgev2.MatrixEventBase[*event.MessageEventContent]{
			Event:      &event.Event{Type: event.EventMessage, Content: event.Content{Raw: raw}},
			Content:    &event.MessageEventContent{MsgType: event.MsgImage},
			OrigSender: origSender,
		}}
	}
	relayed := &bridgev2.OrigSender{}
	sticker := map[string]any{"body": "Aguarde um momento", "url": "mxc://bessa.digital/x"}
	image := map[string]any{"msgtype": "m.image", "body": "foto.jpg", "url": "mxc://bessa.digital/y"}

	cases := []struct {
		name string
		msg  *bridgev2.MatrixMessage
		want bool
	}{
		{"relayed sticker", message(sticker, relayed), true},
		{"relayed image", message(image, relayed), false},
		{"sticker from the login owner", message(sticker, nil), false},
		{"content without raw", message(nil, relayed), false},
	}
	for _, c := range cases {
		if got := isRelayedSticker(c.msg); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestWithOwnerRelayHeader(t *testing.T) {
	var relay bridgeconfig.RelayConfig
	err := yaml.Unmarshal([]byte(`
enabled: true
message_formats:
  m.text: '<b>@{{ .Sender.UserID.Localpart }}</b>:<br>{{ .Message }}'
`), &relay)
	if err != nil {
		t.Fatal(err)
	}
	client := func(loginID networkid.UserLoginID) *WhatsAppClient {
		return &WhatsAppClient{
			Main: &WhatsAppConnector{
				Bridge: &bridgev2.Bridge{Config: &bridgeconfig.BridgeConfig{Relay: relay}},
				Config: Config{RelayHeaderLogins: []string{"553198856461"}},
			},
			UserLogin: &bridgev2.UserLogin{UserLogin: &database.UserLogin{ID: loginID}},
		}
	}
	company, personal := client("553198856461"), client("553192226233")
	relayed := &bridgev2.Portal{Relay: &bridgev2.UserLogin{}}
	textEvent := &event.Event{Type: event.EventMessage, Sender: "@denis:bessa.digital"}
	text := func() *event.MessageEventContent {
		return &event.MessageEventContent{MsgType: event.MsgText, Body: "Bom dia"}
	}

	got, err := company.withOwnerRelayHeader(relayed, nil, textEvent, text())
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != "**@denis**:\nBom dia" {
		t.Errorf("listed login in relayed portal: got body %q", got.Body)
	}

	unchanged := []struct {
		name       string
		client     *WhatsAppClient
		portal     *bridgev2.Portal
		origSender *bridgev2.OrigSender
		evt        *event.Event
		content    *event.MessageEventContent
	}{
		{"login not listed", personal, relayed, nil, textEvent, text()},
		{"already relayed", company, relayed, &bridgev2.OrigSender{}, textEvent, text()},
		{"portal without relay", company, &bridgev2.Portal{}, nil, textEvent, text()},
		{"sticker", company, relayed, nil, &event.Event{Type: event.EventSticker}, &event.MessageEventContent{Body: "figurinha"}},
		{"msgtype without format", company, relayed, nil, textEvent, &event.MessageEventContent{MsgType: event.MsgNotice, Body: "aviso"}},
	}
	for _, c := range unchanged {
		got, err := c.client.withOwnerRelayHeader(c.portal, c.origSender, c.evt, c.content)
		if err != nil || got != c.content {
			t.Errorf("%s: want content unchanged, got %+v (err %v)", c.name, got, err)
		}
	}
}

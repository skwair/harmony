package harmony

import (
	"testing"
	"time"

	"github.com/skwair/harmony/discord"
)

func TestMessageMemberPermissions(t *testing.T) {
	c, err := NewClient("test")
	if err != nil {
		t.Fatal(err)
	}
	messages := make(chan *discord.Message, 1)
	receive := func(m *discord.Message) { messages <- m }
	c.OnMessageCreate(receive)
	c.OnMessageUpdate(receive)
	for _, event := range []string{eventMessageCreate, eventMessageUpdate} {
		payload := []byte(`{"guild_id":"g","author":{"id":"a"},"member":{"roles":[]}}`)
		if err := c.dispatch(event, payload); err != nil {
			t.Fatal(err)
		}
		select {
		case m := <-messages:
			g := &discord.Guild{ID: "g", OwnerID: "owner", Roles: []discord.Role{{ID: "g"}}}
			ch := &discord.Channel{GuildID: "g", PermissionOverwrites: []discord.PermissionOverwrite{
				{ID: "a", Type: 1, Allow: discord.PermissionSendMessages},
			}}
			if got := m.Member.PermissionsIn(g, ch); got != discord.PermissionSendMessages {
				t.Errorf("%s: member permissions = %d, want SendMessages", event, got)
			}
		case <-time.After(time.Second):
			t.Fatalf("no message for %s", event)
		}
	}
}

func TestPopulateMessageMemberSkipsIncompleteOrExplicitUsers(t *testing.T) {
	author := discord.User{ID: "author"}
	member := discord.GuildMember{Roles: []string{}}
	for _, msg := range []discord.Message{
		{GuildID: "g", Author: author},
		{GuildID: "g", Member: member},
		{GuildID: "g", Author: author, WebhookID: "hook", Member: member},
		{Author: author, Member: member},
		{GuildID: "g", Author: author, Member: discord.GuildMember{Roles: []string{}, User: &discord.User{ID: "explicit"}}},
	} {
		before := msg.Member.User
		populateMessageMember(&msg)
		if msg.Member.User != before {
			t.Errorf("unexpected change to member user: %v", msg.Member.User)
		}
	}
}

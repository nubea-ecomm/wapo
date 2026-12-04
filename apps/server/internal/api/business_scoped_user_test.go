package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"wapo.local/server/internal/store"
)

// A user who adopted a WhatsApp username reaches the business without a phone
// number: Meta identifies them only by a business-scoped user ID (BSUID).
func TestInboxRepliesToUserIdentifiedOnlyByBusinessScopedID(t *testing.T) {
	s, h, p, key := fixture(t)
	ctx := context.Background()
	c := metaTestConnection(t, s, p, "waba-"+p, "phone-"+p)
	c["access_token"] = s.Store.Seal("provider-token", p)

	if err := s.Store.Put(ctx, p, "connections", str(c, "id"), c, false); err != nil {
		t.Fatal(err)
	}

	const user = "CO.13491208655302741918"

	var sent store.Object

	meta := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &sent)

		write(w, 200, store.Object{"messaging_product": "whatsapp", "contacts": []any{store.Object{"input": user, "user_id": user}}, "messages": []any{store.Object{"id": "wamid.reply"}}})
	}))
	defer meta.Close()

	s.Meta.BaseURL = meta.URL
	s.Meta.Version = "v24.0"

	inbound := store.Object{"object": "whatsapp_business_account", "entry": []any{store.Object{"id": c["business_account_id"], "changes": []any{store.Object{"field": "messages", "value": store.Object{
		"metadata": store.Object{"phone_number_id": c["external_id"]},
		"contacts": []any{store.Object{"profile": store.Object{"name": "Claudia"}, "user_id": user, "username": "claudia"}},
		"messages": []any{store.Object{"id": "wamid.hello", "from_user_id": user, "username": "claudia", "type": "text", "text": store.Object{"body": "Hola"}}},
	}}}}}}

	if status, body := postMetaWebhook(t, h.URL, "/hooks/meta", inbound, s.Config.MetaAppSecret); status != 200 {
		t.Fatalf("inbound webhook failed: %d %s", status, body)
	}

	conversationID := store.ConversationID(str(c, "id"), user)

	conversation, err := s.Store.Get(ctx, p, "conversations", conversationID)
	if err != nil || str(conversation, "contact") != user || str(conversation, "contact_name") != "Claudia" {
		t.Fatalf("conversation was not keyed by the BSUID: %#v %v", conversation, err)
	}

	contact, err := s.Store.Get(ctx, p, "contacts", conversationID)
	if err != nil || str(contact, "phone_number") != "" || str(contact, "business_scoped_user_id") != user {
		t.Fatalf("BSUID was stored as a phone number: %#v %v", contact, err)
	}

	status, body := request(t, h.URL, key, "POST", "/v1/conversations/"+url.PathEscape(conversationID)+"/messages", store.Object{"text": "Hola Claudia"}, "bsuid-reply")
	expect(t, status, 201, body)

	if sent["recipient"] != user || sent["to"] != nil {
		t.Fatalf("reply was not addressed through Meta's recipient field: %#v", sent)
	}

	reply, err := s.Store.Get(ctx, p, "messages", "wamid.reply")
	if err != nil || str(reply, "conversation_id") != conversationID {
		t.Fatalf("reply left the conversation: %#v %v", reply, err)
	}
}

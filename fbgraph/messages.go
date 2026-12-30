package fbgraph

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/pedidopago/wabaman-contrib/v2/util"
)

// valid types:
// 		text
// 		image
//      audio
//      video
//      document
//      template
//      contacts
//      hsm (interactive)

type MessageObject struct {
	MessagingProduct string `json:"messaging_product"`
	// MessagingAccountID is the Messaging account (the WABA ID) the send is
	// billed to. Needed only when the token reaches more than one on the number.
	// https://developers.facebook.com/documentation/business-messaging/whatsapp/account-model-evolution/messaging/
	MessagingAccountID string `json:"messaging_account_id,omitempty"`
	// To carries the recipient's phone number. Leave empty when addressing a
	// BSUID recipient — use Recipient instead (see routeBSUIDRecipient).
	To string `json:"to,omitempty"`
	// Recipient carries a business-scoped user ID (BSUID) or parent BSUID when
	// the recipient has no available phone number (username adopter). Meta
	// rejects a BSUID placed in `to`, so it must go here.
	Recipient     string                    `json:"recipient,omitempty"`
	Type          string                    `json:"type"`
	RecipientType string                    `json:"recipient_type"` // default: individual
	Text          *TextObject               `json:"text,omitempty"`
	Template      *TemplateObject           `json:"template,omitempty"`
	Interactive   *InteractiveMessageObject `json:"interactive,omitempty"`
	Image         *MediaObject              `json:"image,omitempty"`
	Audio         *MediaObject              `json:"audio,omitempty"`
	Document      *MediaObject              `json:"document,omitempty"`
	Video         *MediaObject              `json:"video,omitempty"`
	Sticker       *MediaObject              `json:"sticker,omitempty"`
	Contacts      []ContactObject           `json:"contacts,omitempty"`
	Location      *LocationObject           `json:"location,omitempty"`
	Context       *MessageContext           `json:"context,omitempty"`

	Reaction *ReactionObject `json:"reaction,omitempty"`

	// Direct Send: a text or interactive message with Category utility or
	// authentication goes out as a template Meta generates, outside the 24h
	// window. Empty Category is a normal (service) message.
	// https://developers.facebook.com/documentation/business-messaging/whatsapp/direct-send
	Category         DirectSendCategory `json:"category,omitempty"`
	DirectSendConfig *DirectSendConfig  `json:"direct_send_config,omitempty"`
	// TTLSeconds is only accepted with a Category (utility 30..43200,
	// authentication 30..900).
	TTLSeconds int `json:"ttl_seconds,omitempty"`
	// TODO: add more objects at:
	// https://developers.facebook.com/docs/whatsapp/cloud-api/reference/messages#text-object
}

// DirectSendCategory is the category field of a Direct Send message.
type DirectSendCategory string

const (
	DirectSendUtility        DirectSendCategory = "utility"
	DirectSendAuthentication DirectSendCategory = "authentication"
)

// DirectSendConfig names the template Direct Send creates or reuses (utility
// only; ^[a-z0-9_]+$, unique in the WABA) instead of auto-matching one.
type DirectSendConfig struct {
	TemplateName string `json:"template_name,omitempty"`
}

// routeBSUIDRecipient moves a BSUID identifier out of the `to` field into the
// dedicated `recipient` field, per Meta's send contract: a BSUID in `to` is
// rejected, and username adopters have no phone number to place in `to`. It is
// a no-op when `to` holds a phone number or when Recipient is already set.
// Called by the client just before a message is sent.
func (m *MessageObject) routeBSUIDRecipient() {
	if m == nil {
		return
	}
	if m.Recipient == "" && util.IsBSUID(m.To) {
		m.Recipient = m.To
		m.To = ""
	}
}

type ReactionObject struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
}

type MessageContext struct {
	MessageID string `json:"message_id,omitempty"`
}

type TextObject struct {
	Body       string `json:"body"`
	PreviewURL bool   `json:"preview_url"`
}

// UnmarshalJSON also takes preview_url as a string: Meta sends it that way in
// standby.message_echoes, even when the sender passed a boolean. One mismatch
// would discard the whole webhook.
func (t *TextObject) UnmarshalJSON(b []byte) error {
	var raw struct {
		Body       string `json:"body"`
		PreviewURL any    `json:"preview_url"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	t.Body = raw.Body
	t.PreviewURL = raw.PreviewURL == true || raw.PreviewURL == "true"
	return nil
}

type ComponentHolder interface {
	GetComponents() []TemplateComponent
}

type TemplateObject struct {
	// Namespace  string              `json:"namespace,omitempty"`
	Namespace  string              `json:"-"`
	Name       string              `json:"name"`
	Language   *LanguageObject     `json:"language,omitempty"`
	Components []TemplateComponent `json:"components,omitempty"`
}

func (t *TemplateObject) GetComponents() []TemplateComponent {
	return t.Components
}

type ContactObject struct {
	Addresses []ContactAddress `json:"addresses,omitempty"`
	Birthday  string           `json:"birthday,omitempty"`
	Emails    []ContactEmail   `json:"emails,omitempty"`
	Name      ContactName      `json:"name"`
	Org       ContactOrg       `json:"org"`
	Phones    []ContactPhone   `json:"phones,omitempty"`
	URLs      []ContactURL     `json:"urls,omitempty"`
	// Origin is set on INBOUND contacts webhooks (REQUEST_CONTACT_INFO / shared
	// contact). "contact_request" = the user shared their own number by tapping a
	// REQUEST_CONTACT_INFO button; "other" = a contact shared directly in chat.
	Origin string `json:"origin,omitempty"`
	// Vcard is the shared contact's vCard, present on INBOUND webhooks when
	// origin is "other". Omitted for "contact_request".
	Vcard string `json:"vcard,omitempty"`
}

type ContactName struct {
	FormattedName string `json:"formatted_name"`        // full name
	FirstName     string `json:"first_name"`            // first name
	LastName      string `json:"last_name"`             // last name
	MiddleName    string `json:"middle_name,omitempty"` // middle name
	Suffix        string `json:"suffix,omitempty"`      // suffix
	Prefix        string `json:"prefix,omitempty"`      // prefix
}

type ContactPhone struct {
	Phone string `json:"phone"` // phone number
	Type  string `json:"type"`  // phone type
	WAID  string `json:"wa_id"` // whatsapp ID
}

type ContactOrg struct {
	Company    string `json:"company"`    // company name
	Department string `json:"department"` // department
	Title      string `json:"title"`      // job title
}

type ContactURL struct {
	URL  string `json:"url"`  // URL
	Type string `json:"type"` // URL type
}

type ContactAddress struct {
	Street      string `json:"street"`       // street number and name
	City        string `json:"city"`         // city
	State       string `json:"state"`        // state code
	ZIP         string `json:"zip"`          // zip code
	Country     string `json:"country"`      // country name
	CountryCode string `json:"country_code"` // country code
	Type        string `json:"type"`         // address type
}

type ContactEmail struct {
	Email string `json:"email"` // email address
	Type  string `json:"type"`  // email type
}

type LanguageObject struct {
	Code string `json:"code"`
}

type TemplateComponent struct {
	Type       string                       `json:"type"`
	SubType    string                       `json:"sub_type,omitempty"`
	Parameters []TemplateComponentParameter `json:"parameters"`
	Index      *int                         `json:"index,omitempty"`
	Cards      []TemplateCardComponent      `json:"cards,omitempty"`
}

type TemplateCardComponent struct {
	CardIndex  *int                `json:"card_index,omitempty"`
	Components []TemplateComponent `json:"components"`
}

func (t *TemplateCardComponent) GetComponents() []TemplateComponent {
	return t.Components
}

type TemplateComponentParameter struct {
	Type     string              `json:"type"`
	Image    *ImageParameters    `json:"image,omitempty"`
	Payload  string              `json:"payload,omitempty"`
	Text     string              `json:"text,omitempty"`
	Currency *CurrencyParameters `json:"currency,omitempty"`
	DateTime *DateTimeParameters `json:"date_time,omitempty"`
	Video    *VideoParameters    `json:"video,omitempty"`
	Document *MediaObject        `json:"document,omitempty"`
}

// ImageParameters is present when type = "image"
type ImageParameters struct {
	// ID is an uploaded media ID. Either ID or Link is used; ID takes precedence.
	ID   string `json:"id,omitempty"`
	Link string `json:"link,omitempty"`
}

// VideoParameters is present when type = "video"
type VideoParameters struct {
	// ID is an uploaded media ID. Either ID or Link is used; ID takes precedence.
	ID   string `json:"id,omitempty"`
	Link string `json:"link,omitempty"`
}

type CurrencyParameters struct {
	FallbackValue string `json:"fallback_value"`
	Code          string `json:"code"`
	// Amount multiplied by 1000
	Amount1000 float64 `json:"amount_1000"`
}

type DateTimeParameters struct {
	FallbackValue string `json:"fallback_value"`
}

type MessageObjectResult struct {
	MessagingProduct string          `json:"messaging_product"`
	Contacts         []ContactResult `json:"contacts"`
	Messages         []MessageResult `json:"messages"`
}

type ContactResult struct {
	Input string `json:"input"`
	WAID  string `json:"wa_id"`
}

type MessageResult struct {
	ID string `json:"id"`
}

type GraphError struct {
	Message        string    `json:"message"`          // present in v17+
	Type           string    `json:"type"`             // present in v17+
	Code           int       `json:"code"`             // present in v17+
	ErrorSubcode   int       `json:"error_subcode"`    // present in v17+
	IsTransient    bool      `json:"is_transient"`     // present in v17+
	ErrorUserTitle string    `json:"error_user_title"` // present in v17+
	ErrorUserMsg   string    `json:"error_user_msg"`   // present in v17+
	ErrorData      ErrorData `json:"error_data"`
	FBTraceID      string    `json:"fbtrace_id"`
	HTTPStatusCode int       `json:"http_status_code"` // this is not originally in the response
}

// type AutoGenerated struct {
// 	Error struct {
// 		Message        string `json:"message"`
// 		Type           string `json:"type"`
// 		Code           int    `json:"code"`
// 		ErrorSubcode   int    `json:"error_subcode"`
// 		IsTransient    bool   `json:"is_transient"`
// 		ErrorUserTitle string `json:"error_user_title"`
// 		ErrorUserMsg   string `json:"error_user_msg"`
// 		FbtraceID      string `json:"fbtrace_id"`
// 	} `json:"error"`
// }

func (er *GraphError) Error() string {
	sb := new(strings.Builder)
	sb.WriteString(er.Message)
	sb.WriteString("\n")
	sb.WriteString(er.Type)
	sb.WriteString("\n")
	sb.WriteString("Code: " + strconv.Itoa(er.Code))
	sb.WriteString("\n")
	sb.WriteString("fbtrace_id: " + er.FBTraceID)
	return sb.String()
}

// AsGraphError reports whether err is, or wraps, a *GraphError.
//
// It walks the chain via errors.As. It used to be a bare type assertion, which
// made the Graph error's position in the chain part of the contract: any
// caller-visible wrapping broke every switch on it, silently. Consumers had
// already started reaching for errors.As directly to work around that.
func AsGraphError(err error) (*GraphError, bool) {
	if ge, ok := errors.AsType[*GraphError](err); ok {
		return ge, true
	}

	return nil, false
}

type ErrorData struct {
	MessagingProduct string `json:"messaging_product"`
	Details          string `json:"details"`
}

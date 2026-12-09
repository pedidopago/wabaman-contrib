package whapi

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/pedidopago/wabaman-contrib/v2/fbgraph"
	wtypes "github.com/pedidopago/wabaman-contrib/v2/shared-types"
	"github.com/pedidopago/wabaman-contrib/v2/wsapi"
	"github.com/rs/zerolog/log"
)

type WebhookObjectType string

const (
	WebhookObjectWhatsappBusinessAccount WebhookObjectType = "whatsapp_business_account"
)

//TODO: coexist follow-up https://developers.facebook.com/docs/whatsapp/embedded-signup/custom-flows/onboarding-business-app-users

// Disparalha:
// https://developers.facebook.com/apps/482087044545101/whatsapp-business/wa-settings/?business_id=1033582667966734

// TODO: check this page periodically for updates:
// https://developers.facebook.com/docs/whatsapp/cloud-api/webhooks/components

// WebhookObject - Webhooks are triggered when a customer performs an action or
// the status for a message a business sends a customer changes. You get a webhooks notification:
//
//	When a customer performs an action
//	  Sends a text message to the business
//	  Sends an image, video, audio, document, or sticker to the business
//	  Sends contact information to the business
//	  Sends location information to the business
//	  Clicks a reply button set up by the business
//	  Clicks a call-to-actions button on an Ad that Clicks to WhatsApp
//	  Clicks an item on a business' list
//	  Updates their profile information such as their phone number
//
//	When the status for a message received by a business changes (includes pricing information)
//	  delivered
//	  read
//	  sent
type WebhookObject struct {
	Object WebhookObjectType `json:"object"`
	Entry  []EntryObject     `json:"entry"`
}

type EntryObject struct {
	ID string `json:"id"` // WHATSAPP-BUSINESS-ACCOUNT-ID
	// Time is the unix time (seconds) Meta stamped on the entry. Sent on
	// account-level fields such as account_update; absent (zero) on messages.
	Time    int64          `json:"time,omitzero"`
	Changes []ChangeObject `json:"changes"`
}

type ChangeObjectField string

const (
	ChangeObjectFieldMessages                     ChangeObjectField = "messages"
	ChangeObjectFieldContacts                     ChangeObjectField = "contacts"
	ChangeObjectFieldErrors                       ChangeObjectField = "errors"
	ChangeObjectFieldStatuses                     ChangeObjectField = "statuses"
	ChangeObjectFieldHistory                      ChangeObjectField = "history"
	ChangeObjectFieldSMBMessageEchoes             ChangeObjectField = "smb_message_echoes"
	ChangeObjectFieldSMBAppStateSync              ChangeObjectField = "smb_app_state_sync"
	ChangeObjectFieldCalls                        ChangeObjectField = "calls"
	ChangeObjectFieldMessageTemplateQualityUpdate ChangeObjectField = "message_template_quality_update"
	ChangeObjectFieldUserIDUpdate                 ChangeObjectField = "user_id_update"
	// ChangeObjectFieldAccountUpdate carries WABA-level account events --
	// notably the Marketing Messages Lite terms acceptance. Unlike the
	// message fields it has NO phone number in its metadata, because it is
	// about the account, not about any one number.
	ChangeObjectFieldAccountUpdate ChangeObjectField = "account_update"
)

type ChangeObject struct {
	Field ChangeObjectField `json:"field"`
	Value *ValueObject      `json:"value"`
}

// ValueObject - The value object contains details for the change that triggered
// the webhook. This object is nested within the changes array of the entry array.
type ValueObject struct {
	// The value is whatsapp.
	MessagingProduct string `json:"messaging_product,omitempty"`
	// Array of contacts objects with information for the customer who sent a
	// message to the business.
	Contacts []ContactObject `json:"contacts,omitempty"`
	// Array of error objects with information received when a message failed.
	Errors []ErrorObject `json:"errors,omitempty"`
	// Information about a message received by the business that is subscribed
	// to the webhook.
	Messages []MessageObject `json:"messages,omitempty"`
	// Status for a message that was sent by the business that is subscribed to the webhook.
	Statuses []StatusObject `json:"statuses,omitempty"`
	// History for a message that was sent by the business that is subscribed to the webhook.
	Histories []HistoryObject `json:"history,omitempty"`
	// Message echoes for a message that was sent by the business that is subscribed to the webhook.
	MessageEchoes []MessageEHObject `json:"message_echoes,omitempty"`
	// State sync for a message that was sent by the business that is subscribed to the webhook.
	StateSync []StateSyncObject `json:"state_sync,omitempty"`
	// UserPreferences https://developers.facebook.com/docs/whatsapp/cloud-api/webhooks/reference/user_preferences
	UserPreferences []UserPreferencesObject `json:"user_preferences,omitempty"`
	// Calls https://developers.facebook.com/docs/whatsapp/cloud-api/calling/user-initiated-calls
	Calls []CallObject `json:"calls,omitempty"`
	// UserIDUpdate notifies that a user's business-scoped user ID (BSUID) changed,
	// e.g. after a phone number change.
	UserIDUpdate []UserIDUpdateObject `json:"user_id_update,omitempty"`
	// Metadata for the business that is subscribed to the webhook.
	Metadata ValueObjectMetadata `json:"metadata"`

	// template specific fields:

	Event                   string `json:"event,omitempty"`
	MessageTemplateID       uint64 `json:"message_template_id,omitempty"`
	MessageTemplateName     string `json:"message_template_name,omitempty"`
	MessageTemplateLanguage string `json:"message_template_language,omitempty"`
	Reason                  string `json:"reason,omitempty"`
	MessageTemplateCategory string `json:"message_template_category,omitempty"`
	// template quality update fields:
	PreviousQualityScore string `json:"previous_quality_score,omitempty"`
	NewQualityScore      string `json:"new_quality_score,omitempty"`
	// only included if template disabled
	DisableInfo struct {
		DisableDate string `json:"disable_date,omitempty"`
	} `json:"disable_info"`
	// only included if template locked or unlocked
	OtherInfo struct {
		Title       string `json:"title,omitempty"`
		Description string `json:"description,omitempty"`
	} `json:"other_info"`
	// only included if template rejected with INVALID_FORMAT reason
	RejectionInfo struct {
		Reason         string `json:"reason,omitempty"`
		Recommendation string `json:"recommendation,omitempty"`
	} `json:"rejection_info"`

	// account_update specific fields. The event name itself arrives in Event,
	// which template updates also use.
	WABAInfo *WABAInfoObject `json:"waba_info,omitempty"`
	// PartnerClientCertificationInfo is set on
	// PARTNER_CLIENT_CERTIFICATION_STATUS_UPDATE.
	PartnerClientCertificationInfo *PartnerClientCertificationInfoObject `json:"partner_client_certification_info,omitempty"`
	// ViolationInfo and RestrictionInfo are set on ACCOUNT_RESTRICTION;
	// RestrictionInfo only while a restriction is active.
	ViolationInfo   *ViolationInfoObject    `json:"violation_info,omitempty"`
	RestrictionInfo []RestrictionInfoObject `json:"restriction_info,omitempty"`

	// Conversation Routing.

	// ConversationContext is Meta's AI summary of the thread so far, sent on a
	// messages webhook (or a control_passed handover) when we pick up a thread
	// another responder was handling.
	ConversationContext *ConversationContextObject `json:"conversation_context,omitempty"`

	// messaging_handovers fields. Type is control_passed or control_taken.
	Sender        *HandoverSenderObject    `json:"sender,omitempty"`
	Recipient     *HandoverRecipientObject `json:"recipient,omitempty"`
	Type          HandoverType             `json:"type,omitempty"`
	Timestamp     Timestamp                `json:"timestamp,omitempty"`
	ControlPassed *HandoverControlObject   `json:"control_passed,omitempty"`
	ControlTaken  *HandoverControlObject   `json:"control_taken,omitempty"`

	// Standby is the standby field: activity on a thread another responder
	// owns. We must not reply to it.
	Standby *StandbyObject `json:"standby,omitempty"`
}

// UnmarshalJSON accepts message_template_id as either a JSON number or a
// quoted string: Meta sends both, and a string failed the whole webhook
// payload.
func (v *ValueObject) UnmarshalJSON(data []byte) error {
	type plain ValueObject
	aux := struct {
		*plain
		MessageTemplateID json.Number `json:"message_template_id,omitempty"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.MessageTemplateID == "" {
		return nil
	}
	id, err := strconv.ParseUint(aux.MessageTemplateID.String(), 10, 64)
	if err != nil {
		return fmt.Errorf("parse message_template_id %q: %w", aux.MessageTemplateID, err)
	}
	v.MessageTemplateID = id
	return nil
}

// GetContactProfileName returns the contact profile name for the given waid or userID.
func (v ValueObject) GetContactProfileName(waidOrUserID string) string {
	if waidOrUserID == "" {
		return ""
	}

	if v := v.GetContactProfileNameByUserID(waidOrUserID); v != "" {
		return v
	}

	return v.GetContactProfileNameByWAID(waidOrUserID)
}

// GetContactProfileNameByWAID returns the contact profile name for the given waid.
func (v ValueObject) GetContactProfileNameByWAID(waid string) string {
	for _, c := range v.Contacts {
		if c.WAID == waid {
			return c.Profile.Name
		}
	}
	return ""
}

// GetContactProfileNameByUserID returns the contact profile name for the given userID.
func (v ValueObject) GetContactProfileNameByUserID(userID string) string {
	for _, c := range v.Contacts {
		if c.UserID == userID {
			return c.Profile.Name
		}
	}
	return ""
}

// GetContactProfileUsername returns the contact profile name for the given waid or userID.
func (v ValueObject) GetContactProfileUsername(waidOrUserID string) string {
	if waidOrUserID == "" {
		return ""
	}

	if v := v.GetContactProfileUsernameByUserID(waidOrUserID); v != "" {
		return v
	}

	return v.GetContactProfileUsernameByWAID(waidOrUserID)
}

// GetContactProfileUsernameByWAID returns the contact profile name for the given waid.
func (v ValueObject) GetContactProfileUsernameByWAID(waid string) string {
	for _, c := range v.Contacts {
		if c.WAID == waid {
			return c.Profile.Username
		}
	}
	return ""
}

// GetContactProfileUsernameByUserID returns the contact profile name for the given userID.
func (v ValueObject) GetContactProfileUsernameByUserID(userID string) string {
	for _, c := range v.Contacts {
		if c.UserID == userID {
			return c.Profile.Username
		}
	}
	return ""
}

// ValueObject.Event types when `value` is a template event
const (
	// Indicates the template has been approved and can now be sent in template messages.
	TemplateEventApproved = "APPROVED"
	// ndicates the template has been archived to keep the list of templates in WhatsApp manager clean.
	TemplateEventArchived = "ARCHIVED"
	// Indicates the template has been deleted.
	TemplateEventDeleted = "DELETED"
	// Indicates the template has been disabled due to user feedback.
	TemplateEventDisabled = "DISABLED"
	// Indicates the template has received negative feedback and is at risk of being disabled.
	TemplateEventFlagged = "FLAGGED"
	// Indicates the template is in the appeal process.
	TemplateEventInAppeal = "IN_APPEAL"
	// Indicates the WhatsApp Business Account template is at its template limit.
	TemplateEventLimitExceeded = "LIMIT_EXCEEDED"
	// Indicates the template has been locked and cannot be edited.
	TemplateEventLocked = "LOCKED"
	// Indicates the template has been paused.
	TemplateEventPaused = "PAUSED"
	// Indicates the template is undergoing template review.
	TemplateEventPending = "PENDING"
	// Indicates the template is no longer flagged or disabled and can be sent in template messages again.
	TemplateEventReinstated = "REINSTATED"
	// Indicates template has been deleted via WhatsApp Manager.
	TemplateEventPendingDeletion = "PENDING_DELETION"
	// Indicates the template has been rejected. You can edit the template to have it
	// undergo template review again or appeal the rejection.
	TemplateEventRejected = "REJECTED"
)

type ValueObjectMetadata struct {
	DisplayPhoneNumber string `json:"display_phone_number,omitempty"` // PHONE-NUMBER
	PhoneNumberID      string `json:"phone_number_id,omitempty"`      // PHONE-NUMBER-ID
}

// ContactObject contains information for the customer who sent a message to the business.
type ContactObject struct {
	// The customer's WhatsApp ID. A business can respond to a message using this ID.
	WAID string `json:"wa_id"`
	// An object containing customer profile information.
	Profile struct {
		Name     string `json:"name"`
		Username string `json:"username,omitempty"`
	} `json:"profile"`
	// The customer's business-scoped user ID (BSUID). This is a unique, alphanumeric
	// identifier scoped per business. When a user adopts a WhatsApp username, this field
	// will be populated even when wa_id no longer contains the phone number.
	UserID string `json:"user_id,omitempty"`
	// The customer's business-scoped parent user ID, shared across business
	// portfolios enrolled in the same parent BSUID account.
	ParentUserID string `json:"parent_user_id,omitempty"`
}

type MessageObjectType string

// All MessageObjectTypes
const (
	MOTypeAudio       MessageObjectType = "audio"
	MOTypeButton      MessageObjectType = "button"
	MOTypeDocument    MessageObjectType = "document"
	MOTypeText        MessageObjectType = "text"
	MOTypeImage       MessageObjectType = "image"
	MOTypeInteractive MessageObjectType = "interactive"
	MOTypeContacts    MessageObjectType = "contacts"
	MOTypeSticker     MessageObjectType = "sticker"
	MOTypeSystem      MessageObjectType = "system" // for customer number change messages
	MOTypeUnknown     MessageObjectType = "unknown"
	MOTypeVideo       MessageObjectType = "video"
	MOTypeReaction    MessageObjectType = "reaction"
	MOTypeLocation    MessageObjectType = "location"
	MOTypeUnsupported MessageObjectType = "unsupported"
)

func (m MessageObjectType) String() string {
	return string(m)
}

func (m MessageObjectType) IsValid() bool {
	switch m {
	case MOTypeAudio, MOTypeButton, MOTypeDocument, MOTypeText, MOTypeImage, MOTypeInteractive, MOTypeSticker, MOTypeSystem, MOTypeUnknown, MOTypeVideo, MOTypeReaction, MOTypeContacts, MOTypeLocation:
		return true
	}
	return false
}

type CommonMessageObject interface {
	GetType() string
	GetID() string
	GetFrom() string
	GetFromUserID() string
	GetTo() string
	GetToUserID() string
	GetTimestamp() string
	StructName() string
}

// MessageObject - The messages array of objects is nested within the value object
// and is triggered when a customer updates their profile information or a customer
// sends a message to the business that is subscribed to the webhook.
type MessageObject struct {
	// When the messages type is set to audio, including voice messages, this
	// object is included in the messages object:
	Audio *MessageObjectAudio `json:"audio,omitempty"`
	// When the messages type field is set to button, this object is included in
	// the messages object:
	Button *MessageObjectButton `json:"button,omitempty"`
	// When the messages type field is set to button, this object is included
	// in the messages object. The context for a message that was forwarded or
	// in an inbound reply from the customer.
	Context *MessageObjectContext `json:"context,omitempty"`
	// When messages type is set to document, this object is included in the
	// messages object.
	Document *MessageObjectDocument `json:"document,omitempty"`
	Errors   []ErrorObject          `json:"errors,omitempty"`
	// The customer's phone number who sent the message to the business.
	From string `json:"from"`
	// Business-scoped user ID (BSUID) of the sender.
	FromUserID string `json:"from_user_id,omitempty"`
	// Business-scoped parent user ID of the sender.
	FromParentUserID string `json:"from_parent_user_id,omitempty"`
	// Only included if incoming message sent in a group
	GroupID string `json:"group_id,omitempty"`
	// The ID for the message that was received by the business. You could use
	// messages endpoint to mark this specific message as read.
	ID string `json:"id"`
	// A webhook is triggered when a customer's phone number or profile
	// information has been updated. See messages system identity
	Identity *MessageObjectIdentity `json:"identity,omitempty"`
	// When messages type is set to image, this object is included in the messages object.
	Image *MessageObjectImage `json:"image,omitempty"`
	// When a customer selected a button or list reply, this object is included
	// in the messages object.
	Interactive *MessageObjectInteractive `json:"interactive,omitempty"`
	Contacts    []fbgraph.ContactObject   `json:"contacts,omitempty"`
	// A customer clicked an ad that redirects them to WhatsApp, this object
	// is included in the messages object.
	Referral *wtypes.MessageObjectReferral `json:"referral,omitempty"`
	// When messages type is set to sticker, this object is included in the
	// messages object.
	Sticker *MessageObjectSticker `json:"sticker,omitempty"`
	// When messages type is set to system, a customer has updated their phone
	// number or profile information, this object is included in the messages object.
	System *MessageObjectSystem `json:"system,omitempty"`
	// When messages type is set to location.
	Location *MessageObjectLocation `json:"location,omitempty"`
	// When messages type is set to text, this object is included. This object
	// includes the following field:
	Text *MessageObjectText `json:"text,omitempty"`
	// The time when the customer sent the message to the business.
	Timestamp string                 `json:"timestamp"`
	Type      MessageObjectType      `json:"type"`
	Video     *MessageObjectVideo    `json:"video,omitempty"`
	Reaction  *MessageObjectReaction `json:"reaction,omitempty"`
}

func (m MessageObject) GetType() string {
	return string(m.Type)
}

func (m MessageObject) GetID() string {
	return m.ID
}

func (m MessageObject) GetFrom() string {
	return m.From
}

func (m MessageObject) GetFromUserID() string {
	return m.FromUserID
}

// GetTo is a noop for incoming messages.
func (m MessageObject) GetTo() string {
	return ""
}

// GetToUserID is a noop for incoming messages.
func (m MessageObject) GetToUserID() string {
	return ""
}

func (m MessageObject) StructName() string {
	return "whapi.MessageObject"
}

func (m MessageObject) GetTimestamp() string {
	return m.Timestamp
}

type MessageObjectAudio struct {
	ID       string `json:"id"`        // ID for the audio file
	MimeType string `json:"mime_type"` // Mime type of the audio file
}

type MessageObjectButton struct {
	// The payload for a button set up by the business that a customer clicked
	// as part of an interactive message
	Payload string `json:"payload"`
	// Button text
	Text string `json:"text"`
}

type MessageObjectContext struct {
	// Set to true if the message received by the business has been forwarded
	Forwarded bool `json:"forwarded"`
	// Set to true if the message received by the business has been forwarded
	// more than 5 times.
	FrequentlyForwarded bool `json:"frequently_forwarded"`
	// The WhatsApp ID for the customer who replied to an inbound message
	From string `json:"from"`
	// The message ID for the sent message for an inbound reply
	ID string `json:"id"`
}

type MessageObjectDocument struct {
	// Caption for the document, if provided
	Caption string `json:"caption"`
	// Name for the file on the sender's device
	Filename string `json:"filename"`
	Ha256    string `json:"ha256"`
	// Mime type of the document file
	MimeType string `json:"mime_type"`
	// ID for the document
	ID string `json:"id"`
}

type MessageObjectIdentity struct {
	// State of acknowledgment for the messages system customer_identity_changed
	Acknowledged string `json:"acknowledged"`
	// The time when the WhatsApp Business Management API detected the customer may have changed their profile information
	CreatedTimestamp string `json:"created_timestamp"`
	// The ID for the messages system customer_identity_changed
	Hash string `json:"hash"`
}

type MessageObjectImage struct {
	// Caption for the image, if provided
	Caption string `json:"caption"`
	// Image hash
	Sha256 string `json:"sha256"`
	// ID for the image
	ID string `json:"id"`
	// Mime type for the image
	MimeType string `json:"mime_type"`
}

type MessageObjectInteractive struct {
	// button_reply, list_reply, or call_permission_reply
	Type string `json:"type"`
	// Sent when a customer clicks a button
	ButtonReply *ButtonReply `json:"button_reply,omitempty"`
	// Sent when a customer selects an item from a list
	ListReply *ListReply `json:"list_reply,omitempty"`
	// Sent when a customer responds to a call permission request (accept/reject, temporary/permanent),
	// or when permission is automatically granted/revoked.
	CallPermissionReply *CallPermissionReply `json:"call_permission_reply,omitempty"`
}

type ButtonReply struct {
	// Unique ID of a button
	ID string `json:"id"`
	// Title of a button
	Title string `json:"title"`
}

type ListReply struct {
	// Unique ID of the selected list item
	ID string `json:"id"`
	// Title of the selected list item
	Title string `json:"title"`
	// Description of the selected row
	Description string `json:"description"`
}

// CallPermissionReply represents the customer's response to a call permission request,
// delivered inside messages[].interactive when interactive.type == "call_permission_reply".
//
// ResponseSource distinguishes a user-initiated decision from an automatic one
// (the latter happens on callback_permission_status grants and on the auto-revoke
// after 4 consecutive unanswered business-initiated calls).
type CallPermissionReply struct {
	// accept or reject
	Response string `json:"response"`
	// Whether the permission is permanent (true) or temporary (false). For temporary
	// permissions, ExpirationTimestamp is set. For reject responses, this is false.
	IsPermanent bool `json:"is_permanent"`
	// Unix timestamp (as string per Meta convention) when a temporary permission expires.
	// Absent for permanent permissions and for reject responses.
	ExpirationTimestamp Timestamp `json:"expiration_timestamp,omitempty"`
	// user_action or automatic
	ResponseSource string `json:"response_source"`
}

type MessageObjectSticker struct {
	// image/webp
	MimeType string `json:"mime_type"`
	// Hash for the sticker
	Sha256 string `json:"sha256"`
	// ID for the sticker
	ID string `json:"id"`
}

type MessageObjectSystem struct {
	// Type of system update.
	Type SystemMessageType `json:"type"`
	// Describes the change to the customer's identity or phone number
	Body string `json:"body"`
	// Hash for the identity fetched from server
	Identity string `json:"identity"`
	// New WhatsApp ID for the customer when their phone number is updated. Available on webhook versions V11 and below
	NewWaId string `json:"new_wa_id"`
	// New WhatsApp ID for the customer when their phone number is updated. Available on webhook versions V12 and above
	WaId string `json:"wa_id"`
	// The WhatsApp ID for the customer prior to the update
	Customer string `json:"customer"`
	// New business-scoped user ID (BSUID) for the customer when their phone
	// number is updated (type user_changed_user_id).
	UserID string `json:"user_id,omitempty"`
	// New business-scoped parent user ID for the customer when their phone
	// number is updated (type user_changed_user_id).
	ParentUserID string `json:"parent_user_id,omitempty"`
}

// IsNumberChange reports whether this update is a phone number change, under
// either webhook version's type name.
func (s MessageObjectSystem) IsNumberChange() bool {
	return s.Type == SysMsgTypeUserChangedNumber || s.Type == SysMsgTypeCustomerChangedNumber
}

// NewNumber returns the customer's new WhatsApp ID on a phone number change:
// WaId on webhook v12 and above, NewWaId on v11 and below.
func (s MessageObjectSystem) NewNumber() string {
	if s.WaId != "" {
		return s.WaId
	}
	return s.NewWaId
}

type MessageObjectLocation = fbgraph.LocationObject

type SystemMessageType string

const (
	// A customer changed their phone number (webhook v11 and below). The new
	// number is in NewWaId.
	SysMsgTypeCustomerChangedNumber SystemMessageType = "customer_changed_number"
	// A customer changed their phone number (webhook v12 and above). The
	// message's From is the previous number and the new one is in WaId.
	SysMsgTypeUserChangedNumber SystemMessageType = "user_changed_number"
	// A customer changed their profile information
	SysMsgTypeCustomerIdentityChanged SystemMessageType = "customer_identity_changed"
	// A customer's business-scoped user ID (BSUID) changed, e.g. after a phone number change
	SysMsgTypeUserChangedUserID SystemMessageType = "user_changed_user_id"
)

// UserIDUpdateObject describes a change to a user's business-scoped user ID
// (BSUID), delivered via the user_id_update webhook field.
type UserIDUpdateObject struct {
	// The customer's WhatsApp ID, if available.
	WAID string `json:"wa_id,omitempty"`
	// Describes the reason for the update, e.g. "User changed phone number".
	Detail string `json:"detail,omitempty"`
	// The previous and current business-scoped user IDs.
	UserID UserIDUpdateChange `json:"user_id"`
	// The previous and current business-scoped parent user IDs, if available.
	ParentUserID *UserIDUpdateChange `json:"parent_user_id,omitempty"`
	// Unix timestamp of the update.
	Timestamp Timestamp `json:"timestamp,omitempty"`
}

// UserIDUpdateChange holds the previous and current values of an updated ID.
type UserIDUpdateChange struct {
	Previous string `json:"previous"`
	Current  string `json:"current"`
}

type MessageObjectText struct {
	// The text of the message.
	Body string `json:"body"`
}

type MessageObjectVideo struct {
	// The caption for the video, if provided
	Caption string `json:"caption"`
	// The name for the file on the sender's device
	Filename string `json:"filename"`
	// The hash for the video
	Sha256 string `json:"sha256"`
	// The ID for the video
	ID string `json:"id"`
	// The mime type for the video file
	MimeType string `json:"mime_type"`
}

type MessageObjectReaction struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
}

type StatusObject struct {
	// Information about the conversation.
	Conversation *StatusConversationObject `json:"conversation,omitempty"`
	// The ID for the message that the business that is subscribed to the webhooks
	// sent to a customer
	ID string `json:"id"`
	// An object containing billing information.
	Pricing *StatusPricingObject `json:"pricing,omitempty"`
	// The customer's WhatsApp ID. A business can respond to a customer using
	// this ID. This ID may not match the customer's phone number, which is
	// returned by the API as input when sending a message to the customer.
	RecipientID string `json:"recipient_id"`
	// Business-scoped user ID (BSUID) of the recipient. Meta names this field
	// recipient_user_id on status webhooks (only present for delivered/read).
	RecipientUserID string `json:"recipient_user_id,omitempty"`
	// Business-scoped parent user ID of the recipient.
	RecipientParentUserID string                      `json:"recipient_parent_user_id,omitempty"`
	Status                MessageStatus               `json:"status"`
	Timestamp             string                      `json:"timestamp,omitempty"`
	Errors                []wsapi.FBStatusObjectError `json:"errors,omitempty"`
	// Type is the kind of status entry. Currently empty (default) for message status webhooks,
	// and "call" for the calls status webhook variant introduced for business-initiated calling.
	Type string `json:"type,omitempty"`
	// BizOpaqueCallbackData is the arbitrary string the business passed in when initiating
	// a call (or accepting one). Echoed back in subsequent call-related webhooks.
	BizOpaqueCallbackData string `json:"biz_opaque_callback_data,omitempty"`
}

func (s StatusObject) JSONPrintErrors() string {
	if len(s.Errors) == 1 {
		eout, err := json.MarshalIndent(s.Errors[0], "", "  ")
		if err != nil {
			log.Error().Err(err).Msg("failed to marshal error")
			return fmt.Sprint(s.Errors[0])
		}
		return string(eout)
	}
	eouts := struct {
		Errors []wsapi.FBStatusObjectError `json:"errors"`
	}{Errors: s.Errors}
	eout, err := json.MarshalIndent(eouts, "", "  ")
	if err != nil {
		log.Error().Err(err).Msg("failed to marshal errors")
		return fmt.Sprint(s.Errors)
	}
	return string(eout)
}

func (s StatusObject) JSONReasonError() *wsapi.SentMessageFailedReason {
	if len(s.Errors) == 1 {
		return &wsapi.SentMessageFailedReason{
			Code:           s.Errors[0].Code,
			Title:          s.Errors[0].Title,
			Href:           s.Errors[0].Href,
			LocalizedError: GetLocalizedError(s.Errors[0].Code),
		}
	}

	for i, e := range s.Errors {
		s.Errors[i].LocalizedError = GetLocalizedError(e.Code)
	}

	return &wsapi.SentMessageFailedReason{
		Errors: s.Errors,
	}
}

//TODO: obtain all fields from https://developers.facebook.com/docs/graph-api/webhooks/reference/whatsapp_business_account/#history

type ChunkPhase int

const (
	ChunkPhaseDayOne ChunkPhase = iota
	ChunkPhaseDayOneTo90
	ChunkPhaseDay90To180
)

type HistoryObject struct {
	Metadata struct {
		Phase      ChunkPhase `json:"phase"`
		ChunkOrder int        `json:"chunk_order"` // Indicates chunk number, which you can use to order sets of webhooks sequentially.
		Progress   int        `json:"progress"`    // min 0, max 100; Indicates percentage total of synchronization progress.
	} `json:"metadata"`
	Threads []HistoryThreadObject `json:"threads"`
	Errors  []HistoryErrorObject  `json:"errors,omitempty"`
}

type HistoryErrorObject struct {
	Code      int    `json:"code"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	ErrorData struct {
		Details string `json:"details"`
	} `json:"error_data"`
}

type HistoryThreadObject struct {
	ID      string `json:"id"` // WHATSAPP_USER_PHONE_NUMBER - The WhatsApp user's phone number.
	Context struct {
		WAID         string `json:"wa_id,omitempty"`          // WHATSAPP_USER_PHONE_NUMBER
		UserID       string `json:"user_id,omitempty"`        // BSUID
		ParentUserID string `json:"parent_user_id,omitempty"` // Only included if parent BSUIDs enabled before sync request
		Username     string `json:"username,omitempty"`       // Only included if user has enabled usernames feature before sync request
	} `json:"context"`
	Messages []MessageEHObject `json:"messages"`
}

//TODO: obtain all fields from https://developers.facebook.com/docs/graph-api/webhooks/reference/whatsapp_business_account/#smb_message_echoes

type MessageEHObject struct {
	From             string                  `json:"from"`                          // BUSINESS_OR_WHATSAPP_USER_PHONE_NUMBER
	FromUserID       string                  `json:"from_user_id,omitempty"`        // Business-scoped user ID (BSUID) of the sender
	FromParentUserID string                  `json:"from_parent_user_id,omitempty"` // Business-scoped parent user ID of the sender
	To               string                  `json:"to"`                            // only included if SMB message echo; BUSINESS_OR_WHATSAPP_USER_PHONE_NUMBER
	ToUserID         string                  `json:"to_user_id,omitempty"`          // Business-scoped user ID (BSUID) of the recipient
	ToParentUserID   string                  `json:"to_parent_user_id,omitempty"`   // Business-scoped parent user ID of the recipient
	ID               string                  `json:"id"`                            // WHATSAPP_MESSAGE_ID
	Timestamp        string                  `json:"timestamp"`                     // DEVICE_TIMESTAMP
	Type             string                  `json:"type"`                          // MESSAGE_TYPE
	Text             *fbgraph.TextObject     `json:"text,omitempty"`
	Image            *fbgraph.MediaObject    `json:"image,omitempty"`
	Audio            *fbgraph.MediaObject    `json:"audio,omitempty"`
	Document         *fbgraph.MediaObject    `json:"document,omitempty"`
	Video            *fbgraph.MediaObject    `json:"video,omitempty"`
	Sticker          *fbgraph.MediaObject    `json:"sticker,omitempty"`
	Contacts         []fbgraph.ContactObject `json:"contacts,omitempty"`
	Location         *MessageObjectLocation  `json:"location,omitempty"`
	Context          *fbgraph.MessageContext `json:"context,omitempty"`
	HistoryContext   struct {
		Status string `json:"status"` // MESSAGE_STATUS - DELIVERED ERROR PENDING PLAYED READ SENT
	} `json:"history_context"`
}

func (m MessageEHObject) GetType() string {
	return string(m.Type)
}

func (m MessageEHObject) GetID() string {
	return m.ID
}

func (m MessageEHObject) GetFrom() string {
	return m.From
}

func (m MessageEHObject) GetFromUserID() string {
	return m.FromUserID
}

func (m MessageEHObject) GetTo() string {
	return m.To
}

func (m MessageEHObject) GetToUserID() string {
	return m.ToUserID
}

func (m MessageEHObject) GetTimestamp() string {
	return m.Timestamp
}

func (m MessageEHObject) StructName() string {
	return "whapi.MessageEHObject"
}

//TODO: obtain all fields from https://developers.facebook.com/docs/graph-api/webhooks/reference/whatsapp_business_account/#smb_app_state_sync

type UserPreferencesObject struct {
	WAID     string                  `json:"wa_id"`
	Detail   string                  `json:"detail"`
	Category UserPreferencesCategory `json:"category"`
	Value    string                  `json:"value"`
	// Timestamp string `json:"timestamp"`
}

// UserPreferencesCategory is the category of a user preference (e.g. marketing).
// See https://developers.facebook.com/docs/whatsapp/cloud-api/webhooks/reference/user_preferences
type UserPreferencesCategory string

const (
	// UserPreferencesCategoryMarketing is sent when a user opts in or out of marketing messages.
	UserPreferencesCategoryMarketing UserPreferencesCategory = "marketing"
)

type StateSyncObjectAction string

const (
	StateSyncObjectActionAdd    StateSyncObjectAction = "add"
	StateSyncObjectActionRemove StateSyncObjectAction = "remove"
)

type StateSyncObject struct {
	Type    string `json:"type"`
	Contact struct {
		FullName    string `json:"full_name"`
		FirstName   string `json:"first_name"`
		PhoneNumber string `json:"phone_number"`
	} `json:"contact"`
	Action   StateSyncObjectAction `json:"action"`
	Metadata struct {
		Timestamp string  `json:"timestamp"`
		Version   float64 `json:"version"`
	} `json:"metadata"`
}

type MessageStatus string

const (
	// A webhook is triggered when a message received by a business has been delivered.
	MessageStatusDelivered MessageStatus = "delivered"
	// A webhook is triggered when a message received by a business has been read.
	MessageStatusRead MessageStatus = "read"
	// A webhook is triggered when a business receives a message from a customer.
	MessageStatusSent MessageStatus = "sent"

	// Call status values for StatusObject when Type == "call".
	MessageStatusCallRinging  MessageStatus = "RINGING"
	MessageStatusCallAccepted MessageStatus = "ACCEPTED"
	MessageStatusCallRejected MessageStatus = "REJECTED"
)

// WhatsApp defines a conversation as a 24-hour session of messaging between a
// person and a business. There is no limit on the number of messages that can
// be exchanged in the fixed 24-hour window. The 24-hour conversation session
// begins when:
//
//	A business-initiated message is delivered to a customer
//	A business’ reply to a customer message is delivered
//
// The 24-hour conversation session is different from the 24-hour customer support
// window. The customer support window is a rolling window that is refreshed when
// a customer-initiated message is delivered to a business. Within the customer
// support window businesses can send free-form messages. Any business-initiated
// message sent more than 24 hours after the last customer message must be a template message.
type StatusConversationObject struct {
	// Represents the ID of the conversation the given status notification belongs to.
	ID string `json:"id"`
	// Indicates who initiated the conversation
	Origin struct {
		Type OriginType `json:"type"`
	}
	// Date when the conversation expires. This field is only present for messages
	// with a `status` set to `sent`.
	ExpirationTimestamp string `json:"expiration_timestamp"`
}

type StatusPricingObject struct {
	// Indicates the conversation category:
	Category PricingCategory `json:"category"`
	// Type of pricing model used by the business. "PMP" (per-message pricing)
	// since 2025-07-01; "CBP" (conversation-based pricing) before that.
	PricingModel string `json:"pricing_model"`
	// Whether Meta charged for this message. Nil when Meta omitted the field.
	//
	// Do not infer this from Category: a utility template delivered inside an
	// open customer service window is free, and reports Billable false with
	// Type PricingTypeFreeCustomerService.
	Billable *bool `json:"billable,omitempty"`
	// Why the message was (or was not) charged. Empty when Meta omitted it.
	Type PricingType `json:"type,omitempty"`
}

// IsBillable reports whether Meta charged for the message. It is false when
// Meta reported no pricing information at all, so callers that must
// distinguish "free" from "unknown" should check Billable and Type directly.
func (p *StatusPricingObject) IsBillable() bool {
	if p == nil {
		return false
	}
	if p.Billable != nil {
		return *p.Billable
	}
	// Older payloads carry no `billable`; fall back to `type` when present.
	return p.Type == PricingTypeRegular
}

// PricingType indicates why a message was charged or exempted.
type PricingType string

const (
	// The message was charged at the rate for its PricingCategory.
	PricingTypeRegular PricingType = "regular"
	// The message was sent inside an open customer service window and was not
	// charged. Note that as of 2026-10-01 Meta charges for utility templates
	// sent in this window.
	PricingTypeFreeCustomerService PricingType = "free_customer_service"
	// The message rode a free entry point conversation and was not charged.
	PricingTypeFreeEntryPoint PricingType = "free_entry_point"
)

type PricingCategory string

const (
	// Indicates an authentication conversation.
	PricingCategoryAuthentication PricingCategory = "authentication"
	// Indicates an authentication-international conversation.
	// https://developers.facebook.com/docs/whatsapp/pricing/authentication-international-rates#authentication-international-rates
	PricingCategoryAuthenticationInternational PricingCategory = "authentication-international"
	// Indicates an marketing conversation.
	PricingCategoryMarketing PricingCategory = "marketing"
	// Indicates a utility conversation.
	PricingCategoryUtility PricingCategory = "utility"
	// Indicates an service conversation.
	PricingCategoryService PricingCategory = "service"
	// Indicates a free entry point conversation.
	// https://developers.facebook.com/docs/whatsapp/pricing#free-entry-point-conversations
	PricingCategoryReferralConversion PricingCategory = "referral_conversion"
	// PricingCategoryMarketingLite indicates a marketing message delivered
	// through the Marketing Messages Lite endpoint.
	//
	// Meta puts marketing_lite in BOTH conversation.origin.type and
	// pricing.category, so a consumer that teaches only the origin switch about
	// it still loses the price: the category falls through to "unknown" and the
	// message is stored unpriced. Rates are the ordinary Cloud API marketing
	// rates -- same money, different delivery route.
	PricingCategoryMarketingLite PricingCategory = "marketing_lite"
)

// AccountUpdateEvent names the event carried by an account_update webhook, in
// ValueObject.Event.
type AccountUpdateEvent string

const (
	// AccountUpdateMMLiteTermsSigned fires when someone with authority inside a
	// business portfolio accepts the Marketing Messages Lite Terms of Service.
	// The acceptance is an act of the PORTFOLIO and cascades to every eligible
	// WABA it owns, so one of these may make several WABAs sendable.
	AccountUpdateMMLiteTermsSigned AccountUpdateEvent = "MM_LITE_TERMS_SIGNED"
	// AccountUpdateAdAccountLinked fires when a WABA has been onboarded to MM
	// Lite through Embedded Signup or the Intent API, granting the partner
	// access to its ad accounts.
	//
	// A DIFFERENT FACT from MM_LITE_TERMS_SIGNED, and a current event rather
	// than a superseded alias: onboarding completing is not the same as the
	// business having accepted the Terms of Service. Recording it as a
	// signature stamps a legal act nobody observed.
	AccountUpdateAdAccountLinked AccountUpdateEvent = "AD_ACCOUNT_LINKED"
	// AccountUpdatePartnerClientCertificationStatusUpdate carries the result of
	// a partner-led business verification (PLBV) submission, in
	// ValueObject.PartnerClientCertificationInfo.
	AccountUpdatePartnerClientCertificationStatusUpdate AccountUpdateEvent = "PARTNER_CLIENT_CERTIFICATION_STATUS_UPDATE"
	// AccountUpdateAccountRestriction reports a policy violation and, while one
	// is active, a restriction (ValueObject.ViolationInfo, RestrictionInfo).
	// Direct Send category misuse arrives here with DIRECT_SEND_* violation
	// types (direct-send/integrity-and-content-guidelines).
	AccountUpdateAccountRestriction AccountUpdateEvent = "ACCOUNT_RESTRICTION"
)

// ViolationInfoObject names the violation of an ACCOUNT_RESTRICTION event.
type ViolationInfoObject struct {
	ViolationType string `json:"violation_type,omitempty"`
}

// RestrictionInfoObject is one active restriction of an ACCOUNT_RESTRICTION
// event, e.g. RESTRICTED_DIRECT_SEND_UTILITY_TEMPLATES.
type RestrictionInfoObject struct {
	RestrictionType string `json:"restriction_type,omitempty"`
	// Expiration: Meta's docs show a placeholder, not a format; Timestamp
	// takes a number or a string.
	Expiration Timestamp `json:"expiration,omitempty"`
}

// PartnerClientCertificationStatus is the PLBV result.
type PartnerClientCertificationStatus string

const (
	PartnerClientCertificationApproved PartnerClientCertificationStatus = "APPROVED"
	PartnerClientCertificationFailed   PartnerClientCertificationStatus = "FAILED"
)

// PartnerClientCertificationInfoObject is the PLBV result for one client
// business portfolio.
type PartnerClientCertificationInfoObject struct {
	// ClientBusinessID is the client's business portfolio id (the WABA's
	// owner_business_id), not the WABA id.
	ClientBusinessID string                           `json:"client_business_id"`
	Status           PartnerClientCertificationStatus `json:"status"`
	// RejectionReasons is ["NONE"] on approval; Meta always sends the field.
	RejectionReasons []string `json:"rejection_reasons"`
}

// WABAInfoObject identifies the account an account_update event is about.
//
// It carries the ids directly, so a consumer never has to infer the portfolio
// from the entry id or from a phone number -- which matters because
// account_update arrives with no phone number at all.
type WABAInfoObject struct {
	WABAID string `json:"waba_id,omitempty"`
	// OwnerBusinessID is the Meta business portfolio (Business Manager) that
	// owns the WABA. Same identifier as fbgraph.OwnerBusiness.ID.
	OwnerBusinessID string `json:"owner_business_id,omitempty"`
}

// Indicates conversation category. This can also be referred to as a conversation entry point
type OriginType string

const (
	// Indicates the conversation was opened by a business sending template
	// categorized as AUTHENTICATION to the customer.
	// This applies any time it has been more than 24 hours since the last customer message.
	OriginTypeAuthentication OriginType = "authentication"
	// Indicates the conversation was opened by a business sending template
	// categorized as MARKETING to the customer. This applies any
	// time it has been more than 24 hours since the last customer message.
	OriginTypeMarketing OriginType = "marketing"
	// Indicates the conversation was opened by a business sending template
	// categorized as UTILITY to the customer. This applies any time it
	// has been more than 24 hours since the last customer message.
	OriginTypeUtility OriginType = "utility"
	// Indicates that the conversation opened by a business replying
	// to a customer within a customer service window.
	OriginTypeService OriginType = "service"
	// Indicates a free entry point conversation.
	OriginTypeReferralConversion OriginType = "referral_conversion"
	// OriginTypeMarketingLite indicates the conversation was opened by a
	// MARKETING template sent through the Marketing Messages Lite endpoint.
	// It is billed exactly as OriginTypeMarketing -- the difference is the
	// delivery route, not the price or the category.
	OriginTypeMarketingLite OriginType = "marketing_lite"
)

type CallObject struct {
	// The WhatsApp call ID
	ID string `json:"id"`
	// The WhatsApp user's phone number (callee)
	To string `json:"to"`
	// Business-scoped user ID (BSUID) of the callee.
	ToUserID string `json:"to_user_id,omitempty"`
	// Business-scoped parent user ID of the callee.
	ToParentUserID string `json:"to_parent_user_id,omitempty"`
	From           string `json:"from"`
	// Business-scoped user ID (BSUID) of the caller (present on user-initiated calls).
	FromUserID string `json:"from_user_id,omitempty"`
	// Business-scoped parent user ID of the caller.
	FromParentUserID string `json:"from_parent_user_id,omitempty"`
	Event            string `json:"event"`
	// O registro de data e hora UNIX do evento de webhook
	Timestamp Timestamp          `json:"timestamp"`
	Session   *CallSessionObject `json:"session,omitempty"`
	// A direção da ligação que está sendo feita.
	//
	// Pode conter:
	//
	// * BUSINESS_INITIATED, para ligações iniciadas pela empresa.
	//
	// * USER_INITIATED, para chamadas iniciadas por um usuário do WhatsApp.
	Direction CallObjectDirection `json:"direction,omitempty"`
	// Uma string arbitrária especificada no parâmetro de consulta biz_payload em um deep
	// link de chamada. Só será retornado se a ligação tiver sido iniciada a partir de um
	// link direto com esse parâmetro.
	// https://developers.facebook.com/documentation/business-messaging/whatsapp/calling/call-button-messages-deep-links#send-payload-data-in-call-deeplink
	DeeplinkPayload string `json:"deeplink_payload,omitempty"`
	// A string arbitrária especificada no campo payload em um botão de chamada. Só será
	// retornado se a ligação tiver sido iniciada em um botão de ligação com carga.
	// https://developers.facebook.com/documentation/business-messaging/whatsapp/calling/call-button-messages-deep-links#send-interactive-message-with-a-whatsapp-call-button
	CTAPayload string `json:"cta_payload"`
	// O registro de data e hora Unix do início da ligação.
	//
	// Presente apenas quando a ligação foi atendida pela outra parte.
	StartTime Timestamp `json:"start_time,omitempty"`
	// O registro de data e hora Unix do término da ligação.
	//
	// Presente apenas quando a ligação foi atendida pela outra parte.
	EndTime Timestamp `json:"end_time,omitempty"`
	// Duração da ligação em segundos.
	//
	// Apenas quando a chamada foi atendida pela outra parte.
	Duration DurationSeconds `json:"duration,omitempty"`
	// Uma string arbitrária que a empresa inclui na ligação para rastreamento e registro.
	//
	// Só será retornado se fornecido por meio de uma
	// [solicitação de início de ligação](https://developers.facebook.com/documentation/business-messaging/whatsapp/calling/reference#initiate-call)
	// ou [solicitação de aceitação de ligação](https://developers.facebook.com/documentation/business-messaging/whatsapp/calling/user-initiated-calls#accept-call).
	BizOpaqueCallbackDate string `json:"biz_opaque_callback_date,omitempty"`
}

type CallObjectDirection string

const (
	CallObjectDirectionUserInitiated     CallObjectDirection = "USER_INITIATED"
	CallObjectDirectionBusinessInitiated CallObjectDirection = "BUSINESS_INITIATED"
)

type CallSessionObject struct {
	SDPType string `json:"sdp_type"`
	// RFC 8866 SDP
	SDP string `json:"sdp"`
}

type ErrorObject struct {
	Code      ErrorCode `json:"code"`
	Title     string    `json:"title"` // ErrorTitle
	Message   string    `json:"message,omitempty"`
	ErrorData struct {
		Details string `json:"details,omitempty"`
	} `json:"error_data"`
}

type ErrorCode int

const (
	// Se não houver um subcódigo, isso indica que o status de login ou o token
	// de acesso expirou, foi revogado ou é inválido. Se houver um subcódigo, consulte-o.
	// Solução possível: obtenha um novo token de acesso
	ECodeAuthException ErrorCode = 0
	// Possivelmente, um problema temporário devido ao tempo de inatividade.
	// Aguarde um momento e refaça a operação.
	// Acesse o painel de status da WhatsApp Business API e verifique se não há
	// erros de ortografia na sua chamada de API.
	ECodeUnknownAPI ErrorCode = 1
	// Um problema temporário devido ao tempo de inatividade. Aguarde um momento
	// e refaça a operação.
	// Acesse o painel de status da WhatsApp Business API.
	ECodeAPIService ErrorCode = 2
	// Indica um problema que envolve recursos ou permissões.
	// Visite o ponto de extremidade referência para garantir que esteja incluindo a
	// permissão necessária na sua chamada.
	ECodeAPIMethod ErrorCode = 3
	// Um problema temporário devido à limitação. Aguarde um momento e refaça a
	// operação ou verifique o volume de solicitações de API.
	ECodeTooManyAPICalls ErrorCode = 4
	// A permissão não foi concedida ou foi removida. Saiba como lidar com
	// permissões ausentes.
	ECodePermissionDenied ErrorCode = 10
	// Talvez o parâmetro não esteja disponível ou pode estar escrito incorretamente.
	// Solução possível: visite o ponto de extremidade referência para verificar se o parâmetro existe.
	ECodeInvalidParameter ErrorCode = 100
)

// TODO: add error codes below

// 190 – Token de acesso expirado

// O token de acesso expirou.
// Solução possível: obtenha um novo token de acesso.

// 200-299 – Permissão de API (múltiplos valores dependem da permissão)

// A permissão não foi concedida ou foi removida. Saiba como lidar com permissões ausentes.

// 200 (subcódigo = 2494049) — Telefone não permitido

// Esse telefone não pode ser integrado à API de Nuvem.

// 368 – Bloqueio temporário devido a violações das políticas

// Aguarde um momento e refaça a operação. Saiba mais sobre a nossa Aplicação de políticas.

// 506 – Publicação duplicada

// Publicações duplicadas não podem ser publicadas consecutivamente.
// Solução possível: altere o conteúdo da publicação e tente novamente.

// 80007 – Problemas de limite de volume

// Você atingiu a limitação de volume da plataforma.

// 131052 – Erro ao baixar mídia

// Falha ao baixar a mídia do remetente.

// 131042 – Elegibilidade da empresa (problema de pagamento)

// Falha ao enviar mensagem devido a um ou mais erros relacionados à forma de pagamento.
// Para resolver esse erro, verifique se a sua conta do WhatsApp Business tem os seguintes itens configurados: fuso horário, moeda e forma de pagamento. Depois, verifique se a sua conta tem solicitações MessagingFor pendentes ou recusadas. Saiba mais sobre a configuração de cobrança.

// 131043 – Mensagem expirada

// Mensagem não enviada durante seu TTL (tempo de vida).

// 130429 – Limitação de volume atingida

// Falha ao enviar a mensagem porque o número de telefone fez envios demais em um curto período.

// 131045 – Certificado não assinado

// Falha ao enviar a mensagem porque ocorreu um erro relacionado ao certificado.

// 131016 – Serviço sobrecarregado

// O serviço está sobrecarregado. Aguarde um momento e refaça a operação. Em caso de problemas, visite o painel de status da Plataforma do WhatsApp Business.

// 131047 – Mensagem de reengajamento

// Falha ao enviar a mensagem porque mais de 24 horas se passaram desde a última vez que o cliente respondeu a este número.
// Solução possível: envie uma mensagem iniciada pela empresa usando um modelo de mensagem para responder.

// 131048 – Limite de taxa de spam atingido

// Falha ao enviar a mensagem porque há um limite de envios que podem ser feitos deste número de telefone. É possível que muitas mensagens anteriores tenham sido bloqueadas ou marcadas como spam.
// Verifique seu status de qualidade no Gerenciador do WhatsApp e visite a documentação Limitações de volume com base em qualidade para saber mais.

// 131000 – Erro genérico

// Falha ao enviar a mensagem devido a um erro desconhecido.

// 131001 – Mensagem muito longa

// O tamanho da mensagem é superior a 4.096 caracteres.

// 131002 – Tipo de destinatário inválido

// O valor recipient_type só pode ser individual.

// 131005 – Acesso negado

// O número já está registrado no WhatsApp. Consulte Como migrar um número de telefone.

// 131006 – Recurso não encontrado

// Arquivo ou recurso não encontrado.

// 131008 – Parâmetro obrigatório ausente

// Um parâmetro obrigatório está ausente. Acesse a referência de ponto de extremidade para saber mais sobre os requisitos de parâmetro.

// 131009 – Valor do parâmetro inválido

// O valor inserido para um parâmetro não é do tipo correto ou há outro problema. Acesse a referência de ponto de extremidade para saber mais sobre os requisitos de parâmetro. Esse erro também é retornado se o telefone do destinatário não for um número de telefone válido do WhatsApp ou se o telefone do remetente não for um número de telefone registrado no WhatsApp.

// 131021 – Usuário incorreto

// Essa mensagem será recebida quando você enviar uma mensagem para si mesmo.

// 131031 – A conta do remetente está bloqueada

// Sua conta foi bloqueada e não poderá enviar mensagens devido a uma violação da política de integridade.
// Consulte a Aplicação da Política da Plataforma do WhatsApp Business para saber mais.

// 131051 – Tipo de mensagem não aceito

// No momento, esse tipo de mensagem não é aceito.

// 131055 — Método não permitido

// O método que você está tentando usar não é permitido.

// 132000 – Incompatibilidade na contagem de parâmetros do modelo

// O número de parâmetros fornecidos não corresponde à quantidade esperada.

// 132001 – Modelo inexistente

// O modelo não existe no idioma especificado ou não foi aprovado.
// Verifique se o modelo foi aprovado e se o nome do modelo e a localidade do idioma estão corretos. Saiba mais.

// 132005 – Texto hidratado do modelo longo demais

// O texto traduzido é longo demais
// Verifique se o modelo foi traduzido corretamente. Saiba mais.

// 132007 – Política de caracteres do formato do modelo violada

// A política de caracteres do formato foi violada
// Saiba mais sobre as diretrizes de modelo de mensagem.

// 132012 – Incompatibilidade no formato do parâmetro do modelo

// O formato do parâmetro não corresponde ao do modelo criado.
// Verifique se o número de respostas do cliente retornado por um modelo é o número exigido por seu modelo. Saiba mais.

// 133000 – Exclusão incompleta

// Uma operação anterior de exclusão falhou. Antes de se registrar novamente, é necessária uma nova tentativa de exclusão.

// 133001 – Erro ao descriptografar

// Por um motivo desconhecido, a descriptografia do blob de backup falhou.

// 133002 – Erro ao descriptografar o blob de backup

// Falha ao descriptografar o blob de backup devido a formato inválido ou senha incorreta.

// 133003 – Erro ao descriptografar o token de recuperação

// Falha ao descriptografar o token de recuperação devido a formato inválido ou senha incorreta.

// 133004 – Servidor temporariamente indisponível

// O servidor de registro está temporariamente indisponível.

// 133005 – PIN de segurança incompatível

// O PIN está incorreto.

// Verifique se você está usando o PIN correto e tente de novo. Saiba mais.

// 133006 – Token de recuperação incorreto

// O token de recuperação usado para a migração está obsoleto.

// 133007 – Conta bloqueada

// A conta foi bloqueada pelo servidor de registro.

// 133008 – Muitas tentativas de PIN

// Foram feitas muitas tentativas de PIN nesta conta.

// 133009 – PIN inserido muito rapidamente

// A solicitação de registro foi feita com muita rapidez.

// Conversation Routing webhook fields.
const (
	FieldMessagingHandovers = "messaging_handovers"
	FieldStandby            = "standby"
)

// HandoverType is a messaging_handovers notification type.
type HandoverType string

const (
	// HandoverControlPassed: a pass made us the thread owner.
	HandoverControlPassed HandoverType = "control_passed"
	// HandoverControlTaken: the escalation partner took a thread we owned.
	HandoverControlTaken HandoverType = "control_taken"
)

// HandoverSenderObject is the WhatsApp user a handover is about. PhoneNumber
// is omitted when the user's number is unavailable (username adopters).
type HandoverSenderObject struct {
	PhoneNumber string `json:"phone_number,omitempty"`
	UserID      string `json:"user_id,omitempty"`
}

// HandoverRecipientObject is the business phone number the thread is on.
type HandoverRecipientObject struct {
	PhoneNumberID      string `json:"phone_number_id"`
	DisplayPhoneNumber string `json:"display_phone_number"`
}

// HandoverControlObject is control_passed or control_taken. Every field is
// optional; key ownership on the role fields (the app id fields are
// deprecated by Meta and not modelled).
type HandoverControlObject struct {
	PreviousOwnerRole   fbgraph.RoutingRole        `json:"previous_owner_role,omitempty"`
	NewOwnerRole        fbgraph.RoutingRole        `json:"new_owner_role,omitempty"`
	Metadata            string                     `json:"metadata,omitempty"`
	ConversationContext *ConversationContextObject `json:"conversation_context,omitempty"`
}

// ConversationContextObject carries a model-generated summary; treat Text as
// prose, not structured data.
type ConversationContextObject struct {
	Type    string `json:"type"`
	Summary *struct {
		Text string `json:"text"`
	} `json:"summary,omitempty"`
}

// SummaryText returns the summary, or "".
func (c *ConversationContextObject) SummaryText() string {
	if c == nil || c.Summary == nil {
		return ""
	}
	return c.Summary.Text
}

// StandbyObject holds one of: Messages (the user wrote on a thread we do not
// own), MessageEchoes (another responder sent a message) or Statuses
// (receipts for another responder's messages). Same schemas as the messages
// field.
type StandbyObject struct {
	Contacts      []ContactObject            `json:"contacts,omitempty"`
	Messages      []MessageObject            `json:"messages,omitempty"`
	MessageEchoes []StandbyMessageEchoObject `json:"message_echoes,omitempty"`
	Statuses      []StatusObject             `json:"statuses,omitempty"`
}

// StandbyMessageEchoObject is a message another responder sent. Message is
// the exact body it passed to POST /messages; Template and Flow carry the
// definitions for template and flow messages.
type StandbyMessageEchoObject struct {
	ID        string                 `json:"id"`
	Timestamp string                 `json:"timestamp"`
	Message   *fbgraph.MessageObject `json:"message,omitempty"`
	Template  json.RawMessage        `json:"template,omitempty"`
	Flow      json.RawMessage        `json:"flow,omitempty"`
}

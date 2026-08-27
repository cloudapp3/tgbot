// Telegram Bot API type definitions aligned with the official docs.
// Source: https://core.telegram.org/bots/api (Bot API 10.3, August 24, 2026)

package tgbot

// AcceptedGiftTypes maps to Telegram Bot API type "AcceptedGiftTypes".
type AcceptedGiftTypes struct {
	UnlimitedGifts      bool `json:"unlimited_gifts"`
	LimitedGifts        bool `json:"limited_gifts"`
	UniqueGifts         bool `json:"unique_gifts"`
	PremiumSubscription bool `json:"premium_subscription"`
	GiftsFromChannels   bool `json:"gifts_from_channels"`
}

// AffiliateInfo maps to Telegram Bot API type "AffiliateInfo".
type AffiliateInfo struct {
	AffiliateUser      *User `json:"affiliate_user,omitempty"`
	AffiliateChat      *Chat `json:"affiliate_chat,omitempty"`
	CommissionPerMille int64 `json:"commission_per_mille"`
	Amount             int64 `json:"amount"`
	NanostarAmount     int64 `json:"nanostar_amount,omitempty"`
}

// Animation maps to Telegram Bot API type "Animation".
type Animation struct {
	FileID       string     `json:"file_id"`
	FileUniqueID string     `json:"file_unique_id"`
	Width        int64      `json:"width"`
	Height       int64      `json:"height"`
	Duration     int64      `json:"duration"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
	FileName     string     `json:"file_name,omitempty"`
	MimeType     string     `json:"mime_type,omitempty"`
	FileSize     int64      `json:"file_size,omitempty"`
}

// Audio maps to Telegram Bot API type "Audio".
type Audio struct {
	FileID       string     `json:"file_id"`
	FileUniqueID string     `json:"file_unique_id"`
	Duration     int64      `json:"duration"`
	Performer    string     `json:"performer,omitempty"`
	Title        string     `json:"title,omitempty"`
	FileName     string     `json:"file_name,omitempty"`
	MimeType     string     `json:"mime_type,omitempty"`
	FileSize     int64      `json:"file_size,omitempty"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
}

// BackgroundFill is a union type in Telegram Bot API.
type BackgroundFill interface {
	isBackgroundFill()
}

// BackgroundFillFreeformGradient maps to Telegram Bot API type "BackgroundFillFreeformGradient".
type BackgroundFillFreeformGradient struct {
	Type   string  `json:"type"`
	Colors []int64 `json:"colors"`
}

func (*BackgroundFillFreeformGradient) isBackgroundFill() {}

// BackgroundFillGradient maps to Telegram Bot API type "BackgroundFillGradient".
type BackgroundFillGradient struct {
	Type          string `json:"type"`
	TopColor      int64  `json:"top_color"`
	BottomColor   int64  `json:"bottom_color"`
	RotationAngle int64  `json:"rotation_angle"`
}

func (*BackgroundFillGradient) isBackgroundFill() {}

// BackgroundFillSolid maps to Telegram Bot API type "BackgroundFillSolid".
type BackgroundFillSolid struct {
	Type  string `json:"type"`
	Color int64  `json:"color"`
}

func (*BackgroundFillSolid) isBackgroundFill() {}

// BackgroundType is a union type in Telegram Bot API.
type BackgroundType interface {
	isBackgroundType()
}

// BackgroundTypeChatTheme maps to Telegram Bot API type "BackgroundTypeChatTheme".
type BackgroundTypeChatTheme struct {
	Type      string `json:"type"`
	ThemeName string `json:"theme_name"`
}

func (*BackgroundTypeChatTheme) isBackgroundType() {}

// BackgroundTypeFill maps to Telegram Bot API type "BackgroundTypeFill".
type BackgroundTypeFill struct {
	Type             string         `json:"type"`
	Fill             BackgroundFill `json:"fill"`
	DarkThemeDimming int64          `json:"dark_theme_dimming"`
}

func (*BackgroundTypeFill) isBackgroundType() {}

// BackgroundTypePattern maps to Telegram Bot API type "BackgroundTypePattern".
type BackgroundTypePattern struct {
	Type       string         `json:"type"`
	Document   *Document      `json:"document"`
	Fill       BackgroundFill `json:"fill"`
	Intensity  int64          `json:"intensity"`
	IsInverted bool           `json:"is_inverted,omitempty"`
	IsMoving   bool           `json:"is_moving,omitempty"`
}

func (*BackgroundTypePattern) isBackgroundType() {}

// BackgroundTypeWallpaper maps to Telegram Bot API type "BackgroundTypeWallpaper".
type BackgroundTypeWallpaper struct {
	Type             string    `json:"type"`
	Document         *Document `json:"document"`
	DarkThemeDimming int64     `json:"dark_theme_dimming"`
	IsBlurred        bool      `json:"is_blurred,omitempty"`
	IsMoving         bool      `json:"is_moving,omitempty"`
}

func (*BackgroundTypeWallpaper) isBackgroundType() {}

// Birthdate maps to Telegram Bot API type "Birthdate".
type Birthdate struct {
	Day   int64 `json:"day"`
	Month int64 `json:"month"`
	Year  int64 `json:"year,omitempty"`
}

// BotAccessSettings maps to Telegram Bot API type "BotAccessSettings".
type BotAccessSettings struct {
	IsAccessRestricted bool   `json:"is_access_restricted"`
	AddedUsers         []User `json:"added_users,omitempty"`
}

// BotCommand maps to Telegram Bot API type "BotCommand".
type BotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
	IsEphemeral bool   `json:"is_ephemeral,omitempty"`
}

// BotCommandScope is a union type in Telegram Bot API.
type BotCommandScope interface {
	isBotCommandScope()
}

// BotCommandScopeAllChatAdministrators maps to Telegram Bot API type "BotCommandScopeAllChatAdministrators".
type BotCommandScopeAllChatAdministrators struct {
	Type string `json:"type"`
}

func (*BotCommandScopeAllChatAdministrators) isBotCommandScope() {}

// BotCommandScopeAllGroupChats maps to Telegram Bot API type "BotCommandScopeAllGroupChats".
type BotCommandScopeAllGroupChats struct {
	Type string `json:"type"`
}

func (*BotCommandScopeAllGroupChats) isBotCommandScope() {}

// BotCommandScopeAllPrivateChats maps to Telegram Bot API type "BotCommandScopeAllPrivateChats".
type BotCommandScopeAllPrivateChats struct {
	Type string `json:"type"`
}

func (*BotCommandScopeAllPrivateChats) isBotCommandScope() {}

// BotCommandScopeChat maps to Telegram Bot API type "BotCommandScopeChat".
type BotCommandScopeChat struct {
	Type   string `json:"type"`
	ChatID any    `json:"chat_id"`
}

func (*BotCommandScopeChat) isBotCommandScope() {}

// BotCommandScopeChatAdministrators maps to Telegram Bot API type "BotCommandScopeChatAdministrators".
type BotCommandScopeChatAdministrators struct {
	Type   string `json:"type"`
	ChatID any    `json:"chat_id"`
}

func (*BotCommandScopeChatAdministrators) isBotCommandScope() {}

// BotCommandScopeChatMember maps to Telegram Bot API type "BotCommandScopeChatMember".
type BotCommandScopeChatMember struct {
	Type   string `json:"type"`
	ChatID any    `json:"chat_id"`
	UserID int64  `json:"user_id"`
}

func (*BotCommandScopeChatMember) isBotCommandScope() {}

// BotCommandScopeDefault maps to Telegram Bot API type "BotCommandScopeDefault".
type BotCommandScopeDefault struct {
	Type string `json:"type"`
}

func (*BotCommandScopeDefault) isBotCommandScope() {}

// BotDescription maps to Telegram Bot API type "BotDescription".
type BotDescription struct {
	Description string `json:"description"`
}

// BotName maps to Telegram Bot API type "BotName".
type BotName struct {
	Name string `json:"name"`
}

// BotShortDescription maps to Telegram Bot API type "BotShortDescription".
type BotShortDescription struct {
	ShortDescription string `json:"short_description"`
}

// BotSubscriptionUpdated maps to Telegram Bot API type "BotSubscriptionUpdated".
type BotSubscriptionUpdated struct {
	User           *User  `json:"user"`
	InvoicePayload string `json:"invoice_payload"`
	State          string `json:"state"`
}

// BusinessBotRights maps to Telegram Bot API type "BusinessBotRights".
type BusinessBotRights struct {
	CanReply                   bool `json:"can_reply,omitempty"`
	CanReadMessages            bool `json:"can_read_messages,omitempty"`
	CanDeleteSentMessages      bool `json:"can_delete_sent_messages,omitempty"`
	CanDeleteAllMessages       bool `json:"can_delete_all_messages,omitempty"`
	CanEditName                bool `json:"can_edit_name,omitempty"`
	CanEditBio                 bool `json:"can_edit_bio,omitempty"`
	CanEditProfilePhoto        bool `json:"can_edit_profile_photo,omitempty"`
	CanEditUsername            bool `json:"can_edit_username,omitempty"`
	CanChangeGiftSettings      bool `json:"can_change_gift_settings,omitempty"`
	CanViewGiftsAndStars       bool `json:"can_view_gifts_and_stars,omitempty"`
	CanConvertGiftsToStars     bool `json:"can_convert_gifts_to_stars,omitempty"`
	CanTransferAndUpgradeGifts bool `json:"can_transfer_and_upgrade_gifts,omitempty"`
	CanTransferStars           bool `json:"can_transfer_stars,omitempty"`
	CanManageStories           bool `json:"can_manage_stories,omitempty"`
}

// BusinessConnection maps to Telegram Bot API type "BusinessConnection".
type BusinessConnection struct {
	ID         string             `json:"id"`
	User       *User              `json:"user"`
	UserChatID int64              `json:"user_chat_id"`
	Date       int64              `json:"date"`
	Rights     *BusinessBotRights `json:"rights,omitempty"`
	IsEnabled  bool               `json:"is_enabled"`
}

// BusinessIntro maps to Telegram Bot API type "BusinessIntro".
type BusinessIntro struct {
	Title   string   `json:"title,omitempty"`
	Message string   `json:"message,omitempty"`
	Sticker *Sticker `json:"sticker,omitempty"`
}

// BusinessLocation maps to Telegram Bot API type "BusinessLocation".
type BusinessLocation struct {
	Address  string    `json:"address"`
	Location *Location `json:"location,omitempty"`
}

// BusinessMessagesDeleted maps to Telegram Bot API type "BusinessMessagesDeleted".
type BusinessMessagesDeleted struct {
	BusinessConnectionID string  `json:"business_connection_id"`
	Chat                 *Chat   `json:"chat"`
	MessageIds           []int64 `json:"message_ids"`
}

// BusinessOpeningHours maps to Telegram Bot API type "BusinessOpeningHours".
type BusinessOpeningHours struct {
	TimeZoneName string                         `json:"time_zone_name"`
	OpeningHours []BusinessOpeningHoursInterval `json:"opening_hours"`
}

// BusinessOpeningHoursInterval maps to Telegram Bot API type "BusinessOpeningHoursInterval".
type BusinessOpeningHoursInterval struct {
	OpeningMinute int64 `json:"opening_minute"`
	ClosingMinute int64 `json:"closing_minute"`
}

// CallbackGame maps to Telegram Bot API type "CallbackGame".
type CallbackGame struct {
}

// CallbackQuery maps to Telegram Bot API type "CallbackQuery".
type CallbackQuery struct {
	ID              string                   `json:"id"`
	From            *User                    `json:"from"`
	Message         MaybeInaccessibleMessage `json:"message,omitempty"`
	InlineMessageID string                   `json:"inline_message_id,omitempty"`
	ChatInstance    string                   `json:"chat_instance"`
	Data            string                   `json:"data,omitempty"`
	GameShortName   string                   `json:"game_short_name,omitempty"`
}

// Chat maps to Telegram Bot API type "Chat".
type Chat struct {
	ID               int64  `json:"id"`
	Type             string `json:"type"`
	Title            string `json:"title,omitempty"`
	Username         string `json:"username,omitempty"`
	FirstName        string `json:"first_name,omitempty"`
	LastName         string `json:"last_name,omitempty"`
	IsForum          bool   `json:"is_forum,omitempty"`
	IsDirectMessages bool   `json:"is_direct_messages,omitempty"`
}

// ChatAdministratorRights maps to Telegram Bot API type "ChatAdministratorRights".
type ChatAdministratorRights struct {
	IsAnonymous             bool `json:"is_anonymous"`
	CanManageChat           bool `json:"can_manage_chat"`
	CanDeleteMessages       bool `json:"can_delete_messages"`
	CanManageVideoChats     bool `json:"can_manage_video_chats"`
	CanRestrictMembers      bool `json:"can_restrict_members"`
	CanPromoteMembers       bool `json:"can_promote_members"`
	CanChangeInfo           bool `json:"can_change_info"`
	CanInviteUsers          bool `json:"can_invite_users"`
	CanPostStories          bool `json:"can_post_stories"`
	CanEditStories          bool `json:"can_edit_stories"`
	CanDeleteStories        bool `json:"can_delete_stories"`
	CanPostMessages         bool `json:"can_post_messages,omitempty"`
	CanEditMessages         bool `json:"can_edit_messages,omitempty"`
	CanPinMessages          bool `json:"can_pin_messages,omitempty"`
	CanManageTopics         bool `json:"can_manage_topics,omitempty"`
	CanManageDirectMessages bool `json:"can_manage_direct_messages,omitempty"`
	CanManageTags           bool `json:"can_manage_tags,omitempty"`
	CanSendWelcomeMessages  bool `json:"can_send_welcome_messages"`
}

// ChatBackground maps to Telegram Bot API type "ChatBackground".
type ChatBackground struct {
	Type BackgroundType `json:"type"`
}

// ChatBoost maps to Telegram Bot API type "ChatBoost".
type ChatBoost struct {
	BoostID        string          `json:"boost_id"`
	AddDate        int64           `json:"add_date"`
	ExpirationDate int64           `json:"expiration_date"`
	Source         ChatBoostSource `json:"source"`
}

// ChatBoostAdded maps to Telegram Bot API type "ChatBoostAdded".
type ChatBoostAdded struct {
	BoostCount int64 `json:"boost_count"`
}

// ChatBoostRemoved maps to Telegram Bot API type "ChatBoostRemoved".
type ChatBoostRemoved struct {
	Chat       *Chat           `json:"chat"`
	BoostID    string          `json:"boost_id"`
	RemoveDate int64           `json:"remove_date"`
	Source     ChatBoostSource `json:"source"`
}

// ChatBoostSource is a union type in Telegram Bot API.
type ChatBoostSource interface {
	isChatBoostSource()
}

// ChatBoostSourceGiftCode maps to Telegram Bot API type "ChatBoostSourceGiftCode".
type ChatBoostSourceGiftCode struct {
	Source string `json:"source"`
	User   *User  `json:"user"`
}

func (*ChatBoostSourceGiftCode) isChatBoostSource() {}

// ChatBoostSourceGiveaway maps to Telegram Bot API type "ChatBoostSourceGiveaway".
type ChatBoostSourceGiveaway struct {
	Source            string `json:"source"`
	GiveawayMessageID int64  `json:"giveaway_message_id"`
	User              *User  `json:"user,omitempty"`
	PrizeStarCount    int64  `json:"prize_star_count,omitempty"`
	IsUnclaimed       bool   `json:"is_unclaimed,omitempty"`
}

func (*ChatBoostSourceGiveaway) isChatBoostSource() {}

// ChatBoostSourcePremium maps to Telegram Bot API type "ChatBoostSourcePremium".
type ChatBoostSourcePremium struct {
	Source string `json:"source"`
	User   *User  `json:"user"`
}

func (*ChatBoostSourcePremium) isChatBoostSource() {}

// ChatBoostUpdated maps to Telegram Bot API type "ChatBoostUpdated".
type ChatBoostUpdated struct {
	Chat  *Chat      `json:"chat"`
	Boost *ChatBoost `json:"boost"`
}

// ChatFullInfo maps to Telegram Bot API type "ChatFullInfo".
type ChatFullInfo struct {
	ID                                 int64                 `json:"id"`
	Type                               string                `json:"type"`
	Title                              string                `json:"title,omitempty"`
	Username                           string                `json:"username,omitempty"`
	FirstName                          string                `json:"first_name,omitempty"`
	LastName                           string                `json:"last_name,omitempty"`
	IsForum                            bool                  `json:"is_forum,omitempty"`
	IsDirectMessages                   bool                  `json:"is_direct_messages,omitempty"`
	AccentColorID                      int64                 `json:"accent_color_id"`
	MaxReactionCount                   int64                 `json:"max_reaction_count"`
	Photo                              *ChatPhoto            `json:"photo,omitempty"`
	ActiveUsernames                    []string              `json:"active_usernames,omitempty"`
	Birthdate                          *Birthdate            `json:"birthdate,omitempty"`
	BusinessIntro                      *BusinessIntro        `json:"business_intro,omitempty"`
	BusinessLocation                   *BusinessLocation     `json:"business_location,omitempty"`
	BusinessOpeningHours               *BusinessOpeningHours `json:"business_opening_hours,omitempty"`
	PersonalChat                       *Chat                 `json:"personal_chat,omitempty"`
	ParentChat                         *Chat                 `json:"parent_chat,omitempty"`
	AvailableReactions                 []ReactionType        `json:"available_reactions,omitempty"`
	BackgroundCustomEmojiID            string                `json:"background_custom_emoji_id,omitempty"`
	ProfileAccentColorID               int64                 `json:"profile_accent_color_id,omitempty"`
	ProfileBackgroundCustomEmojiID     string                `json:"profile_background_custom_emoji_id,omitempty"`
	EmojiStatusCustomEmojiID           string                `json:"emoji_status_custom_emoji_id,omitempty"`
	EmojiStatusExpirationDate          int64                 `json:"emoji_status_expiration_date,omitempty"`
	Bio                                string                `json:"bio,omitempty"`
	HasPrivateForwards                 bool                  `json:"has_private_forwards,omitempty"`
	HasRestrictedVoiceAndVideoMessages bool                  `json:"has_restricted_voice_and_video_messages,omitempty"`
	JoinToSendMessages                 bool                  `json:"join_to_send_messages,omitempty"`
	JoinByRequest                      bool                  `json:"join_by_request,omitempty"`
	Description                        string                `json:"description,omitempty"`
	InviteLink                         string                `json:"invite_link,omitempty"`
	PinnedMessage                      *Message              `json:"pinned_message,omitempty"`
	Permissions                        *ChatPermissions      `json:"permissions,omitempty"`
	AcceptedGiftTypes                  *AcceptedGiftTypes    `json:"accepted_gift_types"`
	CanSendPaidMedia                   bool                  `json:"can_send_paid_media,omitempty"`
	SlowModeDelay                      int64                 `json:"slow_mode_delay,omitempty"`
	UnrestrictBoostCount               int64                 `json:"unrestrict_boost_count,omitempty"`
	MessageAutoDeleteTime              int64                 `json:"message_auto_delete_time,omitempty"`
	HasAggressiveAntiSpamEnabled       bool                  `json:"has_aggressive_anti_spam_enabled,omitempty"`
	HasHiddenMembers                   bool                  `json:"has_hidden_members,omitempty"`
	HasProtectedContent                bool                  `json:"has_protected_content,omitempty"`
	HasVisibleHistory                  bool                  `json:"has_visible_history,omitempty"`
	StickerSetName                     string                `json:"sticker_set_name,omitempty"`
	CanSetStickerSet                   bool                  `json:"can_set_sticker_set,omitempty"`
	CustomEmojiStickerSetName          string                `json:"custom_emoji_sticker_set_name,omitempty"`
	LinkedChatID                       int64                 `json:"linked_chat_id,omitempty"`
	Location                           *ChatLocation         `json:"location,omitempty"`
	Rating                             *UserRating           `json:"rating,omitempty"`
	FirstProfileAudio                  *Audio                `json:"first_profile_audio,omitempty"`
	UniqueGiftColors                   *UniqueGiftColors     `json:"unique_gift_colors,omitempty"`
	PaidMessageStarCount               int64                 `json:"paid_message_star_count,omitempty"`
	GuardBot                           *User                 `json:"guard_bot,omitempty"`
	Community                          *Community            `json:"community,omitempty"`
}

// ChatInviteLink maps to Telegram Bot API type "ChatInviteLink".
type ChatInviteLink struct {
	InviteLink              string `json:"invite_link"`
	Creator                 *User  `json:"creator"`
	CreatesJoinRequest      bool   `json:"creates_join_request"`
	IsPrimary               bool   `json:"is_primary"`
	IsRevoked               bool   `json:"is_revoked"`
	Name                    string `json:"name,omitempty"`
	ExpireDate              int64  `json:"expire_date,omitempty"`
	MemberLimit             int64  `json:"member_limit,omitempty"`
	PendingJoinRequestCount int64  `json:"pending_join_request_count,omitempty"`
	SubscriptionPeriod      int64  `json:"subscription_period,omitempty"`
	SubscriptionPrice       int64  `json:"subscription_price,omitempty"`
}

// ChatJoinRequest maps to Telegram Bot API type "ChatJoinRequest".
type ChatJoinRequest struct {
	Chat       *Chat           `json:"chat"`
	From       *User           `json:"from"`
	UserChatID int64           `json:"user_chat_id"`
	Date       int64           `json:"date"`
	Bio        string          `json:"bio,omitempty"`
	InviteLink *ChatInviteLink `json:"invite_link,omitempty"`
	QueryID    string          `json:"query_id,omitempty"`
}

// ChatLocation maps to Telegram Bot API type "ChatLocation".
type ChatLocation struct {
	Location *Location `json:"location"`
	Address  string    `json:"address"`
}

// ChatMember is a union type in Telegram Bot API.
type ChatMember interface {
	isChatMember()
}

// ChatMemberAdministrator maps to Telegram Bot API type "ChatMemberAdministrator".
type ChatMemberAdministrator struct {
	Status                  string `json:"status"`
	User                    *User  `json:"user"`
	CanBeEdited             bool   `json:"can_be_edited"`
	IsAnonymous             bool   `json:"is_anonymous"`
	CanManageChat           bool   `json:"can_manage_chat"`
	CanDeleteMessages       bool   `json:"can_delete_messages"`
	CanManageVideoChats     bool   `json:"can_manage_video_chats"`
	CanRestrictMembers      bool   `json:"can_restrict_members"`
	CanPromoteMembers       bool   `json:"can_promote_members"`
	CanChangeInfo           bool   `json:"can_change_info"`
	CanInviteUsers          bool   `json:"can_invite_users"`
	CanPostStories          bool   `json:"can_post_stories"`
	CanEditStories          bool   `json:"can_edit_stories"`
	CanDeleteStories        bool   `json:"can_delete_stories"`
	CanPostMessages         bool   `json:"can_post_messages,omitempty"`
	CanEditMessages         bool   `json:"can_edit_messages,omitempty"`
	CanPinMessages          bool   `json:"can_pin_messages,omitempty"`
	CanManageTopics         bool   `json:"can_manage_topics,omitempty"`
	CanManageDirectMessages bool   `json:"can_manage_direct_messages,omitempty"`
	CanManageTags           bool   `json:"can_manage_tags,omitempty"`
	CanSendWelcomeMessages  bool   `json:"can_send_welcome_messages"`
	CustomTitle             string `json:"custom_title,omitempty"`
}

func (*ChatMemberAdministrator) isChatMember() {}

// ChatMemberBanned maps to Telegram Bot API type "ChatMemberBanned".
type ChatMemberBanned struct {
	Status    string `json:"status"`
	User      *User  `json:"user"`
	UntilDate int64  `json:"until_date"`
}

func (*ChatMemberBanned) isChatMember() {}

// ChatMemberLeft maps to Telegram Bot API type "ChatMemberLeft".
type ChatMemberLeft struct {
	Status string `json:"status"`
	User   *User  `json:"user"`
}

func (*ChatMemberLeft) isChatMember() {}

// ChatMemberMember maps to Telegram Bot API type "ChatMemberMember".
type ChatMemberMember struct {
	Status    string `json:"status"`
	Tag       string `json:"tag,omitempty"`
	User      *User  `json:"user"`
	UntilDate int64  `json:"until_date,omitempty"`
}

func (*ChatMemberMember) isChatMember() {}

// ChatMemberOwner maps to Telegram Bot API type "ChatMemberOwner".
type ChatMemberOwner struct {
	Status      string `json:"status"`
	User        *User  `json:"user"`
	IsAnonymous bool   `json:"is_anonymous"`
	CustomTitle string `json:"custom_title,omitempty"`
}

func (*ChatMemberOwner) isChatMember() {}

// ChatMemberRestricted maps to Telegram Bot API type "ChatMemberRestricted".
type ChatMemberRestricted struct {
	Status                string `json:"status"`
	Tag                   string `json:"tag,omitempty"`
	User                  *User  `json:"user"`
	IsMember              bool   `json:"is_member"`
	CanSendMessages       bool   `json:"can_send_messages"`
	CanSendAudios         bool   `json:"can_send_audios"`
	CanSendDocuments      bool   `json:"can_send_documents"`
	CanSendPhotos         bool   `json:"can_send_photos"`
	CanSendVideos         bool   `json:"can_send_videos"`
	CanSendVideoNotes     bool   `json:"can_send_video_notes"`
	CanSendVoiceNotes     bool   `json:"can_send_voice_notes"`
	CanSendPolls          bool   `json:"can_send_polls"`
	CanSendOtherMessages  bool   `json:"can_send_other_messages"`
	CanAddWebPagePreviews bool   `json:"can_add_web_page_previews"`
	CanReactToMessages    bool   `json:"can_react_to_messages"`
	CanEditTag            bool   `json:"can_edit_tag"`
	CanChangeInfo         bool   `json:"can_change_info"`
	CanInviteUsers        bool   `json:"can_invite_users"`
	CanPinMessages        bool   `json:"can_pin_messages"`
	CanManageTopics       bool   `json:"can_manage_topics"`
	UntilDate             int64  `json:"until_date"`
}

func (*ChatMemberRestricted) isChatMember() {}

// ChatMemberUpdated maps to Telegram Bot API type "ChatMemberUpdated".
type ChatMemberUpdated struct {
	Chat                    *Chat           `json:"chat"`
	From                    *User           `json:"from"`
	Date                    int64           `json:"date"`
	OldChatMember           ChatMember      `json:"old_chat_member"`
	NewChatMember           ChatMember      `json:"new_chat_member"`
	InviteLink              *ChatInviteLink `json:"invite_link,omitempty"`
	ViaJoinRequest          bool            `json:"via_join_request,omitempty"`
	ViaChatFolderInviteLink bool            `json:"via_chat_folder_invite_link,omitempty"`
}

// ChatOwnerChanged maps to Telegram Bot API type "ChatOwnerChanged".
type ChatOwnerChanged struct {
	NewOwner *User `json:"new_owner"`
}

// ChatOwnerLeft maps to Telegram Bot API type "ChatOwnerLeft".
type ChatOwnerLeft struct {
	NewOwner *User `json:"new_owner,omitempty"`
}

// ChatPermissions maps to Telegram Bot API type "ChatPermissions".
type ChatPermissions struct {
	CanSendMessages       bool `json:"can_send_messages,omitempty"`
	CanSendAudios         bool `json:"can_send_audios,omitempty"`
	CanSendDocuments      bool `json:"can_send_documents,omitempty"`
	CanSendPhotos         bool `json:"can_send_photos,omitempty"`
	CanSendVideos         bool `json:"can_send_videos,omitempty"`
	CanSendVideoNotes     bool `json:"can_send_video_notes,omitempty"`
	CanSendVoiceNotes     bool `json:"can_send_voice_notes,omitempty"`
	CanSendPolls          bool `json:"can_send_polls,omitempty"`
	CanSendOtherMessages  bool `json:"can_send_other_messages,omitempty"`
	CanAddWebPagePreviews bool `json:"can_add_web_page_previews,omitempty"`
	CanReactToMessages    bool `json:"can_react_to_messages,omitempty"`
	CanEditTag            bool `json:"can_edit_tag,omitempty"`
	CanChangeInfo         bool `json:"can_change_info,omitempty"`
	CanInviteUsers        bool `json:"can_invite_users,omitempty"`
	CanPinMessages        bool `json:"can_pin_messages,omitempty"`
	CanManageTopics       bool `json:"can_manage_topics,omitempty"`
}

// ChatPhoto maps to Telegram Bot API type "ChatPhoto".
type ChatPhoto struct {
	SmallFileID       string `json:"small_file_id"`
	SmallFileUniqueID string `json:"small_file_unique_id"`
	BigFileID         string `json:"big_file_id"`
	BigFileUniqueID   string `json:"big_file_unique_id"`
}

// ChatShared maps to Telegram Bot API type "ChatShared".
type ChatShared struct {
	RequestID int64       `json:"request_id"`
	ChatID    int64       `json:"chat_id"`
	Title     string      `json:"title,omitempty"`
	Username  string      `json:"username,omitempty"`
	Photo     []PhotoSize `json:"photo,omitempty"`
}

// Checklist maps to Telegram Bot API type "Checklist".
type Checklist struct {
	Title                    string          `json:"title"`
	TitleEntities            []MessageEntity `json:"title_entities,omitempty"`
	Tasks                    []ChecklistTask `json:"tasks"`
	OthersCanAddTasks        bool            `json:"others_can_add_tasks,omitempty"`
	OthersCanMarkTasksAsDone bool            `json:"others_can_mark_tasks_as_done,omitempty"`
}

// ChecklistTask maps to Telegram Bot API type "ChecklistTask".
type ChecklistTask struct {
	ID              int64           `json:"id"`
	Text            string          `json:"text"`
	TextEntities    []MessageEntity `json:"text_entities,omitempty"`
	CompletedByUser *User           `json:"completed_by_user,omitempty"`
	CompletedByChat *Chat           `json:"completed_by_chat,omitempty"`
	CompletionDate  int64           `json:"completion_date,omitempty"`
}

// ChecklistTasksAdded maps to Telegram Bot API type "ChecklistTasksAdded".
type ChecklistTasksAdded struct {
	ChecklistMessage *Message        `json:"checklist_message,omitempty"`
	Tasks            []ChecklistTask `json:"tasks"`
}

// ChecklistTasksDone maps to Telegram Bot API type "ChecklistTasksDone".
type ChecklistTasksDone struct {
	ChecklistMessage       *Message `json:"checklist_message,omitempty"`
	MarkedAsDoneTaskIds    []int64  `json:"marked_as_done_task_ids,omitempty"`
	MarkedAsNotDoneTaskIds []int64  `json:"marked_as_not_done_task_ids,omitempty"`
}

// ChosenInlineResult maps to Telegram Bot API type "ChosenInlineResult".
type ChosenInlineResult struct {
	ResultID        string    `json:"result_id"`
	From            *User     `json:"from"`
	Location        *Location `json:"location,omitempty"`
	InlineMessageID string    `json:"inline_message_id,omitempty"`
	Query           string    `json:"query"`
}

// Community maps to Telegram Bot API type "Community".
type Community struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CommunityChatAdded maps to Telegram Bot API type "CommunityChatAdded".
type CommunityChatAdded struct {
	Community *Community `json:"community"`
}

// CommunityChatJoined maps to Telegram Bot API type "CommunityChatJoined".
type CommunityChatJoined struct {
	Community *Community `json:"community"`
}

// CommunityChatRemoved maps to Telegram Bot API type "CommunityChatRemoved".
type CommunityChatRemoved struct {
}

// Contact maps to Telegram Bot API type "Contact".
type Contact struct {
	PhoneNumber string `json:"phone_number"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name,omitempty"`
	UserID      int64  `json:"user_id,omitempty"`
	Vcard       string `json:"vcard,omitempty"`
}

// CopyTextButton maps to Telegram Bot API type "CopyTextButton".
type CopyTextButton struct {
	Text string `json:"text"`
}

// Dice maps to Telegram Bot API type "Dice".
type Dice struct {
	Emoji string `json:"emoji"`
	Value int64  `json:"value"`
}

// DirectMessagePriceChanged maps to Telegram Bot API type "DirectMessagePriceChanged".
type DirectMessagePriceChanged struct {
	AreDirectMessagesEnabled bool  `json:"are_direct_messages_enabled"`
	DirectMessageStarCount   int64 `json:"direct_message_star_count,omitempty"`
}

// DirectMessagesTopic maps to Telegram Bot API type "DirectMessagesTopic".
type DirectMessagesTopic struct {
	TopicID int64 `json:"topic_id"`
	User    *User `json:"user,omitempty"`
}

// DisabledButton maps to Telegram Bot API type "DisabledButton".
type DisabledButton struct {
}

// Document maps to Telegram Bot API type "Document".
type Document struct {
	FileID       string     `json:"file_id"`
	FileUniqueID string     `json:"file_unique_id"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
	FileName     string     `json:"file_name,omitempty"`
	MimeType     string     `json:"mime_type,omitempty"`
	FileSize     int64      `json:"file_size,omitempty"`
}

// EncryptedCredentials maps to Telegram Bot API type "EncryptedCredentials".
type EncryptedCredentials struct {
	Data   string `json:"data"`
	Hash   string `json:"hash"`
	Secret string `json:"secret"`
}

// EncryptedPassportElement maps to Telegram Bot API type "EncryptedPassportElement".
type EncryptedPassportElement struct {
	Type        string         `json:"type"`
	Data        string         `json:"data,omitempty"`
	PhoneNumber string         `json:"phone_number,omitempty"`
	Email       string         `json:"email,omitempty"`
	Files       []PassportFile `json:"files,omitempty"`
	FrontSide   *PassportFile  `json:"front_side,omitempty"`
	ReverseSide *PassportFile  `json:"reverse_side,omitempty"`
	Selfie      *PassportFile  `json:"selfie,omitempty"`
	Translation []PassportFile `json:"translation,omitempty"`
	Hash        string         `json:"hash"`
}

// EphemeralMessageParameters maps to Telegram Bot API type "EphemeralMessageParameters".
type EphemeralMessageParameters struct {
	ReceiverUserID              int64  `json:"receiver_user_id"`
	CallbackQueryID             string `json:"callback_query_id,omitempty"`
	ReplaceCallbackQueryMessage bool   `json:"replace_callback_query_message,omitempty"`
}

// ExternalReplyInfo maps to Telegram Bot API type "ExternalReplyInfo".
type ExternalReplyInfo struct {
	Origin             MessageOrigin       `json:"origin"`
	Chat               *Chat               `json:"chat,omitempty"`
	MessageID          int64               `json:"message_id,omitempty"`
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	Animation          *Animation          `json:"animation,omitempty"`
	Audio              *Audio              `json:"audio,omitempty"`
	Document           *Document           `json:"document,omitempty"`
	LivePhoto          *LivePhoto          `json:"live_photo,omitempty"`
	PaidMedia          *PaidMediaInfo      `json:"paid_media,omitempty"`
	Photo              []PhotoSize         `json:"photo,omitempty"`
	Sticker            *Sticker            `json:"sticker,omitempty"`
	Story              *Story              `json:"story,omitempty"`
	Video              *Video              `json:"video,omitempty"`
	VideoNote          *VideoNote          `json:"video_note,omitempty"`
	Voice              *Voice              `json:"voice,omitempty"`
	HasMediaSpoiler    bool                `json:"has_media_spoiler,omitempty"`
	Checklist          *Checklist          `json:"checklist,omitempty"`
	Contact            *Contact            `json:"contact,omitempty"`
	Dice               *Dice               `json:"dice,omitempty"`
	Game               *Game               `json:"game,omitempty"`
	Giveaway           *Giveaway           `json:"giveaway,omitempty"`
	GiveawayWinners    *GiveawayWinners    `json:"giveaway_winners,omitempty"`
	Invoice            *Invoice            `json:"invoice,omitempty"`
	Location           *Location           `json:"location,omitempty"`
	Poll               *Poll               `json:"poll,omitempty"`
	Venue              *Venue              `json:"venue,omitempty"`
}

// File maps to Telegram Bot API type "File".
type File struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	FileSize     int64  `json:"file_size,omitempty"`
	FilePath     string `json:"file_path,omitempty"`
}

// ForceReply maps to Telegram Bot API type "ForceReply".
type ForceReply struct {
	ForceReply            bool   `json:"force_reply"`
	InputFieldPlaceholder string `json:"input_field_placeholder,omitempty"`
	Selective             bool   `json:"selective,omitempty"`
}

// ForumTopic maps to Telegram Bot API type "ForumTopic".
type ForumTopic struct {
	MessageThreadID   int64  `json:"message_thread_id"`
	Name              string `json:"name"`
	IconColor         int64  `json:"icon_color"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	IsNameImplicit    bool   `json:"is_name_implicit,omitempty"`
}

// ForumTopicClosed maps to Telegram Bot API type "ForumTopicClosed".
type ForumTopicClosed struct {
}

// ForumTopicCreated maps to Telegram Bot API type "ForumTopicCreated".
type ForumTopicCreated struct {
	Name              string `json:"name"`
	IconColor         int64  `json:"icon_color"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	IsNameImplicit    bool   `json:"is_name_implicit,omitempty"`
}

// ForumTopicEdited maps to Telegram Bot API type "ForumTopicEdited".
type ForumTopicEdited struct {
	Name              string `json:"name,omitempty"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
}

// ForumTopicReopened maps to Telegram Bot API type "ForumTopicReopened".
type ForumTopicReopened struct {
}

// Game maps to Telegram Bot API type "Game".
type Game struct {
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	Photo        []PhotoSize     `json:"photo"`
	Text         string          `json:"text,omitempty"`
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	Animation    *Animation      `json:"animation,omitempty"`
}

// GameHighScore maps to Telegram Bot API type "GameHighScore".
type GameHighScore struct {
	Position int64 `json:"position"`
	User     *User `json:"user"`
	Score    int64 `json:"score"`
}

// GeneralForumTopicHidden maps to Telegram Bot API type "GeneralForumTopicHidden".
type GeneralForumTopicHidden struct {
}

// GeneralForumTopicUnhidden maps to Telegram Bot API type "GeneralForumTopicUnhidden".
type GeneralForumTopicUnhidden struct {
}

// Gift maps to Telegram Bot API type "Gift".
type Gift struct {
	ID                     string          `json:"id"`
	Sticker                *Sticker        `json:"sticker"`
	StarCount              int64           `json:"star_count"`
	UpgradeStarCount       int64           `json:"upgrade_star_count,omitempty"`
	IsPremium              bool            `json:"is_premium,omitempty"`
	HasColors              bool            `json:"has_colors,omitempty"`
	TotalCount             int64           `json:"total_count,omitempty"`
	RemainingCount         int64           `json:"remaining_count,omitempty"`
	PersonalTotalCount     int64           `json:"personal_total_count,omitempty"`
	PersonalRemainingCount int64           `json:"personal_remaining_count,omitempty"`
	Background             *GiftBackground `json:"background,omitempty"`
	UniqueGiftVariantCount int64           `json:"unique_gift_variant_count,omitempty"`
	PublisherChat          *Chat           `json:"publisher_chat,omitempty"`
}

// GiftBackground maps to Telegram Bot API type "GiftBackground".
type GiftBackground struct {
	CenterColor int64 `json:"center_color"`
	EdgeColor   int64 `json:"edge_color"`
	TextColor   int64 `json:"text_color"`
}

// GiftInfo maps to Telegram Bot API type "GiftInfo".
type GiftInfo struct {
	Gift                    *Gift           `json:"gift"`
	OwnedGiftID             string          `json:"owned_gift_id,omitempty"`
	ConvertStarCount        int64           `json:"convert_star_count,omitempty"`
	PrepaidUpgradeStarCount int64           `json:"prepaid_upgrade_star_count,omitempty"`
	IsUpgradeSeparate       bool            `json:"is_upgrade_separate,omitempty"`
	CanBeUpgraded           bool            `json:"can_be_upgraded,omitempty"`
	Text                    string          `json:"text,omitempty"`
	Entities                []MessageEntity `json:"entities,omitempty"`
	IsPrivate               bool            `json:"is_private,omitempty"`
	UniqueGiftNumber        int64           `json:"unique_gift_number,omitempty"`
}

// Gifts maps to Telegram Bot API type "Gifts".
type Gifts struct {
	Gifts []Gift `json:"gifts"`
}

// Giveaway maps to Telegram Bot API type "Giveaway".
type Giveaway struct {
	Chats                         []Chat   `json:"chats"`
	WinnersSelectionDate          int64    `json:"winners_selection_date"`
	WinnerCount                   int64    `json:"winner_count"`
	OnlyNewMembers                bool     `json:"only_new_members,omitempty"`
	HasPublicWinners              bool     `json:"has_public_winners,omitempty"`
	PrizeDescription              string   `json:"prize_description,omitempty"`
	CountryCodes                  []string `json:"country_codes,omitempty"`
	PrizeStarCount                int64    `json:"prize_star_count,omitempty"`
	PremiumSubscriptionMonthCount int64    `json:"premium_subscription_month_count,omitempty"`
}

// GiveawayCompleted maps to Telegram Bot API type "GiveawayCompleted".
type GiveawayCompleted struct {
	WinnerCount         int64    `json:"winner_count"`
	UnclaimedPrizeCount int64    `json:"unclaimed_prize_count,omitempty"`
	GiveawayMessage     *Message `json:"giveaway_message,omitempty"`
	IsStarGiveaway      bool     `json:"is_star_giveaway,omitempty"`
}

// GiveawayCreated maps to Telegram Bot API type "GiveawayCreated".
type GiveawayCreated struct {
	PrizeStarCount int64 `json:"prize_star_count,omitempty"`
}

// GiveawayWinners maps to Telegram Bot API type "GiveawayWinners".
type GiveawayWinners struct {
	Chat                          *Chat  `json:"chat"`
	GiveawayMessageID             int64  `json:"giveaway_message_id"`
	WinnersSelectionDate          int64  `json:"winners_selection_date"`
	WinnerCount                   int64  `json:"winner_count"`
	Winners                       []User `json:"winners"`
	AdditionalChatCount           int64  `json:"additional_chat_count,omitempty"`
	PrizeStarCount                int64  `json:"prize_star_count,omitempty"`
	PremiumSubscriptionMonthCount int64  `json:"premium_subscription_month_count,omitempty"`
	UnclaimedPrizeCount           int64  `json:"unclaimed_prize_count,omitempty"`
	OnlyNewMembers                bool   `json:"only_new_members,omitempty"`
	WasRefunded                   bool   `json:"was_refunded,omitempty"`
	PrizeDescription              string `json:"prize_description,omitempty"`
}

// InaccessibleMessage maps to Telegram Bot API type "InaccessibleMessage".
type InaccessibleMessage struct {
	Chat      *Chat `json:"chat"`
	MessageID int64 `json:"message_id"`
	Date      int64 `json:"date"`
}

func (*InaccessibleMessage) isMaybeInaccessibleMessage() {}

// InlineKeyboardButton maps to Telegram Bot API type "InlineKeyboardButton".
type InlineKeyboardButton struct {
	Text                         string                       `json:"text"`
	IconCustomEmojiID            string                       `json:"icon_custom_emoji_id,omitempty"`
	Style                        string                       `json:"style,omitempty"`
	URL                          string                       `json:"url,omitempty"`
	CallbackData                 string                       `json:"callback_data,omitempty"`
	WebApp                       *WebAppInfo                  `json:"web_app,omitempty"`
	LoginURL                     *LoginUrl                    `json:"login_url,omitempty"`
	SwitchInlineQuery            string                       `json:"switch_inline_query,omitempty"`
	SwitchInlineQueryCurrentChat string                       `json:"switch_inline_query_current_chat,omitempty"`
	SwitchInlineQueryChosenChat  *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	CopyText                     *CopyTextButton              `json:"copy_text,omitempty"`
	CallbackGame                 *CallbackGame                `json:"callback_game,omitempty"`
	Pay                          bool                         `json:"pay,omitempty"`
	Disabled                     *DisabledButton              `json:"disabled,omitempty"`
}

// InlineKeyboardMarkup maps to Telegram Bot API type "InlineKeyboardMarkup".
type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
	ForceReply     bool                     `json:"force_reply,omitempty"`
}

// InlineQuery maps to Telegram Bot API type "InlineQuery".
type InlineQuery struct {
	ID       string    `json:"id"`
	From     *User     `json:"from"`
	Query    string    `json:"query"`
	Offset   string    `json:"offset"`
	ChatType string    `json:"chat_type,omitempty"`
	Location *Location `json:"location,omitempty"`
}

// InlineQueryResult is a union type in Telegram Bot API.
type InlineQueryResult interface {
	isInlineQueryResult()
}

// InlineQueryResultArticle maps to Telegram Bot API type "InlineQueryResultArticle".
type InlineQueryResultArticle struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	Title               string                `json:"title"`
	InputMessageContent InputMessageContent   `json:"input_message_content"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	URL                 string                `json:"url,omitempty"`
	Description         string                `json:"description,omitempty"`
	ThumbnailURL        string                `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      int64                 `json:"thumbnail_width,omitempty"`
	ThumbnailHeight     int64                 `json:"thumbnail_height,omitempty"`
}

func (*InlineQueryResultArticle) isInlineQueryResult() {}

// InlineQueryResultAudio maps to Telegram Bot API type "InlineQueryResultAudio".
type InlineQueryResultAudio struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	AudioURL            string                `json:"audio_url"`
	Title               string                `json:"title"`
	Caption             string                `json:"caption,omitempty"`
	ParseMode           string                `json:"parse_mode,omitempty"`
	CaptionEntities     []MessageEntity       `json:"caption_entities,omitempty"`
	Performer           string                `json:"performer,omitempty"`
	AudioDuration       int64                 `json:"audio_duration,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultAudio) isInlineQueryResult() {}

// InlineQueryResultCachedAudio maps to Telegram Bot API type "InlineQueryResultCachedAudio".
type InlineQueryResultCachedAudio struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	AudioFileID         string                `json:"audio_file_id"`
	Caption             string                `json:"caption,omitempty"`
	ParseMode           string                `json:"parse_mode,omitempty"`
	CaptionEntities     []MessageEntity       `json:"caption_entities,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedAudio) isInlineQueryResult() {}

// InlineQueryResultCachedDocument maps to Telegram Bot API type "InlineQueryResultCachedDocument".
type InlineQueryResultCachedDocument struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	Title               string                `json:"title"`
	DocumentFileID      string                `json:"document_file_id"`
	Description         string                `json:"description,omitempty"`
	Caption             string                `json:"caption,omitempty"`
	ParseMode           string                `json:"parse_mode,omitempty"`
	CaptionEntities     []MessageEntity       `json:"caption_entities,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedDocument) isInlineQueryResult() {}

// InlineQueryResultCachedGif maps to Telegram Bot API type "InlineQueryResultCachedGif".
type InlineQueryResultCachedGif struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	GifFileID             string                `json:"gif_file_id"`
	Title                 string                `json:"title,omitempty"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedGif) isInlineQueryResult() {}

// InlineQueryResultCachedMpeg4Gif maps to Telegram Bot API type "InlineQueryResultCachedMpeg4Gif".
type InlineQueryResultCachedMpeg4Gif struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	Mpeg4FileID           string                `json:"mpeg4_file_id"`
	Title                 string                `json:"title,omitempty"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedMpeg4Gif) isInlineQueryResult() {}

// InlineQueryResultCachedPhoto maps to Telegram Bot API type "InlineQueryResultCachedPhoto".
type InlineQueryResultCachedPhoto struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	PhotoFileID           string                `json:"photo_file_id"`
	Title                 string                `json:"title,omitempty"`
	Description           string                `json:"description,omitempty"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedPhoto) isInlineQueryResult() {}

// InlineQueryResultCachedSticker maps to Telegram Bot API type "InlineQueryResultCachedSticker".
type InlineQueryResultCachedSticker struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	StickerFileID       string                `json:"sticker_file_id"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedSticker) isInlineQueryResult() {}

// InlineQueryResultCachedVideo maps to Telegram Bot API type "InlineQueryResultCachedVideo".
type InlineQueryResultCachedVideo struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	VideoFileID           string                `json:"video_file_id"`
	Title                 string                `json:"title"`
	Description           string                `json:"description,omitempty"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedVideo) isInlineQueryResult() {}

// InlineQueryResultCachedVoice maps to Telegram Bot API type "InlineQueryResultCachedVoice".
type InlineQueryResultCachedVoice struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	VoiceFileID         string                `json:"voice_file_id"`
	Title               string                `json:"title"`
	Caption             string                `json:"caption,omitempty"`
	ParseMode           string                `json:"parse_mode,omitempty"`
	CaptionEntities     []MessageEntity       `json:"caption_entities,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultCachedVoice) isInlineQueryResult() {}

// InlineQueryResultContact maps to Telegram Bot API type "InlineQueryResultContact".
type InlineQueryResultContact struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	PhoneNumber         string                `json:"phone_number"`
	FirstName           string                `json:"first_name"`
	LastName            string                `json:"last_name,omitempty"`
	Vcard               string                `json:"vcard,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ThumbnailURL        string                `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      int64                 `json:"thumbnail_width,omitempty"`
	ThumbnailHeight     int64                 `json:"thumbnail_height,omitempty"`
}

func (*InlineQueryResultContact) isInlineQueryResult() {}

// InlineQueryResultDocument maps to Telegram Bot API type "InlineQueryResultDocument".
type InlineQueryResultDocument struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	Title               string                `json:"title"`
	Caption             string                `json:"caption,omitempty"`
	ParseMode           string                `json:"parse_mode,omitempty"`
	CaptionEntities     []MessageEntity       `json:"caption_entities,omitempty"`
	DocumentURL         string                `json:"document_url"`
	MimeType            string                `json:"mime_type"`
	Description         string                `json:"description,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ThumbnailURL        string                `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      int64                 `json:"thumbnail_width,omitempty"`
	ThumbnailHeight     int64                 `json:"thumbnail_height,omitempty"`
}

func (*InlineQueryResultDocument) isInlineQueryResult() {}

// InlineQueryResultGame maps to Telegram Bot API type "InlineQueryResultGame".
type InlineQueryResultGame struct {
	Type          string                `json:"type"`
	ID            string                `json:"id"`
	GameShortName string                `json:"game_short_name"`
	ReplyMarkup   *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

func (*InlineQueryResultGame) isInlineQueryResult() {}

// InlineQueryResultGif maps to Telegram Bot API type "InlineQueryResultGif".
type InlineQueryResultGif struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	GifURL                string                `json:"gif_url"`
	GifWidth              int64                 `json:"gif_width,omitempty"`
	GifHeight             int64                 `json:"gif_height,omitempty"`
	GifDuration           int64                 `json:"gif_duration,omitempty"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	ThumbnailMimeType     string                `json:"thumbnail_mime_type,omitempty"`
	Title                 string                `json:"title,omitempty"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultGif) isInlineQueryResult() {}

// InlineQueryResultLocation maps to Telegram Bot API type "InlineQueryResultLocation".
type InlineQueryResultLocation struct {
	Type                 string                `json:"type"`
	ID                   string                `json:"id"`
	Latitude             float64               `json:"latitude"`
	Longitude            float64               `json:"longitude"`
	Title                string                `json:"title"`
	HorizontalAccuracy   float64               `json:"horizontal_accuracy,omitempty"`
	LivePeriod           int64                 `json:"live_period,omitempty"`
	Heading              int64                 `json:"heading,omitempty"`
	ProximityAlertRadius int64                 `json:"proximity_alert_radius,omitempty"`
	ReplyMarkup          *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent  InputMessageContent   `json:"input_message_content,omitempty"`
	ThumbnailURL         string                `json:"thumbnail_url,omitempty"`
	ThumbnailWidth       int64                 `json:"thumbnail_width,omitempty"`
	ThumbnailHeight      int64                 `json:"thumbnail_height,omitempty"`
}

func (*InlineQueryResultLocation) isInlineQueryResult() {}

// InlineQueryResultMpeg4Gif maps to Telegram Bot API type "InlineQueryResultMpeg4Gif".
type InlineQueryResultMpeg4Gif struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	Mpeg4URL              string                `json:"mpeg4_url"`
	Mpeg4Width            int64                 `json:"mpeg4_width,omitempty"`
	Mpeg4Height           int64                 `json:"mpeg4_height,omitempty"`
	Mpeg4Duration         int64                 `json:"mpeg4_duration,omitempty"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	ThumbnailMimeType     string                `json:"thumbnail_mime_type,omitempty"`
	Title                 string                `json:"title,omitempty"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultMpeg4Gif) isInlineQueryResult() {}

// InlineQueryResultPhoto maps to Telegram Bot API type "InlineQueryResultPhoto".
type InlineQueryResultPhoto struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	PhotoURL              string                `json:"photo_url"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	PhotoWidth            int64                 `json:"photo_width,omitempty"`
	PhotoHeight           int64                 `json:"photo_height,omitempty"`
	Title                 string                `json:"title,omitempty"`
	Description           string                `json:"description,omitempty"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultPhoto) isInlineQueryResult() {}

// InlineQueryResultVenue maps to Telegram Bot API type "InlineQueryResultVenue".
type InlineQueryResultVenue struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	Latitude            float64               `json:"latitude"`
	Longitude           float64               `json:"longitude"`
	Title               string                `json:"title"`
	Address             string                `json:"address"`
	FoursquareID        string                `json:"foursquare_id,omitempty"`
	FoursquareType      string                `json:"foursquare_type,omitempty"`
	GooglePlaceID       string                `json:"google_place_id,omitempty"`
	GooglePlaceType     string                `json:"google_place_type,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ThumbnailURL        string                `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      int64                 `json:"thumbnail_width,omitempty"`
	ThumbnailHeight     int64                 `json:"thumbnail_height,omitempty"`
}

func (*InlineQueryResultVenue) isInlineQueryResult() {}

// InlineQueryResultVideo maps to Telegram Bot API type "InlineQueryResultVideo".
type InlineQueryResultVideo struct {
	Type                  string                `json:"type"`
	ID                    string                `json:"id"`
	VideoURL              string                `json:"video_url"`
	MimeType              string                `json:"mime_type"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	Title                 string                `json:"title"`
	Caption               string                `json:"caption,omitempty"`
	ParseMode             string                `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                  `json:"show_caption_above_media,omitempty"`
	VideoWidth            int64                 `json:"video_width,omitempty"`
	VideoHeight           int64                 `json:"video_height,omitempty"`
	VideoDuration         int64                 `json:"video_duration,omitempty"`
	Description           string                `json:"description,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultVideo) isInlineQueryResult() {}

// InlineQueryResultVoice maps to Telegram Bot API type "InlineQueryResultVoice".
type InlineQueryResultVoice struct {
	Type                string                `json:"type"`
	ID                  string                `json:"id"`
	VoiceURL            string                `json:"voice_url"`
	Title               string                `json:"title"`
	Caption             string                `json:"caption,omitempty"`
	ParseMode           string                `json:"parse_mode,omitempty"`
	CaptionEntities     []MessageEntity       `json:"caption_entities,omitempty"`
	VoiceDuration       int64                 `json:"voice_duration,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
}

func (*InlineQueryResultVoice) isInlineQueryResult() {}

// InlineQueryResultsButton maps to Telegram Bot API type "InlineQueryResultsButton".
type InlineQueryResultsButton struct {
	Text           string      `json:"text"`
	WebApp         *WebAppInfo `json:"web_app,omitempty"`
	StartParameter string      `json:"start_parameter,omitempty"`
}

// InputChecklist maps to Telegram Bot API type "InputChecklist".
type InputChecklist struct {
	Title                    string               `json:"title"`
	ParseMode                string               `json:"parse_mode,omitempty"`
	TitleEntities            []MessageEntity      `json:"title_entities,omitempty"`
	Tasks                    []InputChecklistTask `json:"tasks"`
	OthersCanAddTasks        bool                 `json:"others_can_add_tasks,omitempty"`
	OthersCanMarkTasksAsDone bool                 `json:"others_can_mark_tasks_as_done,omitempty"`
}

// InputChecklistTask maps to Telegram Bot API type "InputChecklistTask".
type InputChecklistTask struct {
	ID           int64           `json:"id"`
	Text         string          `json:"text"`
	ParseMode    string          `json:"parse_mode,omitempty"`
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
}

// InputContactMessageContent maps to Telegram Bot API type "InputContactMessageContent".
type InputContactMessageContent struct {
	PhoneNumber string `json:"phone_number"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name,omitempty"`
	Vcard       string `json:"vcard,omitempty"`
}

func (*InputContactMessageContent) isInputMessageContent() {}

// InputInvoiceMessageContent maps to Telegram Bot API type "InputInvoiceMessageContent".
type InputInvoiceMessageContent struct {
	Title                     string         `json:"title"`
	Description               string         `json:"description"`
	Payload                   string         `json:"payload"`
	ProviderToken             string         `json:"provider_token,omitempty"`
	Currency                  string         `json:"currency"`
	Prices                    []LabeledPrice `json:"prices"`
	MaxTipAmount              int64          `json:"max_tip_amount,omitempty"`
	SuggestedTipAmounts       []int64        `json:"suggested_tip_amounts,omitempty"`
	ProviderData              string         `json:"provider_data,omitempty"`
	PhotoURL                  string         `json:"photo_url,omitempty"`
	PhotoSize                 int64          `json:"photo_size,omitempty"`
	PhotoWidth                int64          `json:"photo_width,omitempty"`
	PhotoHeight               int64          `json:"photo_height,omitempty"`
	NeedName                  bool           `json:"need_name,omitempty"`
	NeedPhoneNumber           bool           `json:"need_phone_number,omitempty"`
	NeedEmail                 bool           `json:"need_email,omitempty"`
	NeedShippingAddress       bool           `json:"need_shipping_address,omitempty"`
	SendPhoneNumberToProvider bool           `json:"send_phone_number_to_provider,omitempty"`
	SendEmailToProvider       bool           `json:"send_email_to_provider,omitempty"`
	IsFlexible                bool           `json:"is_flexible,omitempty"`
}

func (*InputInvoiceMessageContent) isInputMessageContent() {}

// InputLocationMessageContent maps to Telegram Bot API type "InputLocationMessageContent".
type InputLocationMessageContent struct {
	Latitude             float64 `json:"latitude"`
	Longitude            float64 `json:"longitude"`
	HorizontalAccuracy   float64 `json:"horizontal_accuracy,omitempty"`
	LivePeriod           int64   `json:"live_period,omitempty"`
	Heading              int64   `json:"heading,omitempty"`
	ProximityAlertRadius int64   `json:"proximity_alert_radius,omitempty"`
}

func (*InputLocationMessageContent) isInputMessageContent() {}

// InputMedia is a union type in Telegram Bot API.
type InputMedia interface {
	isInputMedia()
}

// InputMediaAnimation maps to Telegram Bot API type "InputMediaAnimation".
type InputMediaAnimation struct {
	Type                  string          `json:"type"`
	Media                 InputFile       `json:"media"`
	Thumbnail             InputFile       `json:"thumbnail,omitempty"`
	Caption               string          `json:"caption,omitempty"`
	ParseMode             string          `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool            `json:"show_caption_above_media,omitempty"`
	Width                 int64           `json:"width,omitempty"`
	Height                int64           `json:"height,omitempty"`
	Duration              int64           `json:"duration,omitempty"`
	HasSpoiler            bool            `json:"has_spoiler,omitempty"`
}

func (*InputMediaAnimation) isInputMedia() {}

func (*InputMediaAnimation) isInputPollMedia() {}

func (*InputMediaAnimation) isInputPollOptionMedia() {}

// InputMediaAudio maps to Telegram Bot API type "InputMediaAudio".
type InputMediaAudio struct {
	Type            string          `json:"type"`
	Media           InputFile       `json:"media"`
	Thumbnail       InputFile       `json:"thumbnail,omitempty"`
	Caption         string          `json:"caption,omitempty"`
	ParseMode       string          `json:"parse_mode,omitempty"`
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	Duration        int64           `json:"duration,omitempty"`
	Performer       string          `json:"performer,omitempty"`
	Title           string          `json:"title,omitempty"`
}

func (*InputMediaAudio) isInputMedia() {}

func (*InputMediaAudio) isInputPollMedia() {}

// InputMediaDocument maps to Telegram Bot API type "InputMediaDocument".
type InputMediaDocument struct {
	Type                        string          `json:"type"`
	Media                       InputFile       `json:"media"`
	Thumbnail                   InputFile       `json:"thumbnail,omitempty"`
	Caption                     string          `json:"caption,omitempty"`
	ParseMode                   string          `json:"parse_mode,omitempty"`
	CaptionEntities             []MessageEntity `json:"caption_entities,omitempty"`
	DisableContentTypeDetection bool            `json:"disable_content_type_detection,omitempty"`
}

func (*InputMediaDocument) isInputMedia() {}

func (*InputMediaDocument) isInputPollMedia() {}

// InputMediaLink maps to Telegram Bot API type "InputMediaLink".
type InputMediaLink struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

func (*InputMediaLink) isInputPollOptionMedia() {}

// InputMediaLivePhoto maps to Telegram Bot API type "InputMediaLivePhoto".
type InputMediaLivePhoto struct {
	Type                  string          `json:"type"`
	Media                 InputFile       `json:"media"`
	Photo                 InputFile       `json:"photo"`
	Caption               string          `json:"caption,omitempty"`
	ParseMode             string          `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool            `json:"show_caption_above_media,omitempty"`
	HasSpoiler            bool            `json:"has_spoiler,omitempty"`
}

func (*InputMediaLivePhoto) isInputMedia() {}

func (*InputMediaLivePhoto) isInputPollMedia() {}

func (*InputMediaLivePhoto) isInputPollOptionMedia() {}

// InputMediaLocation maps to Telegram Bot API type "InputMediaLocation".
type InputMediaLocation struct {
	Type               string  `json:"type"`
	Latitude           float64 `json:"latitude"`
	Longitude          float64 `json:"longitude"`
	HorizontalAccuracy float64 `json:"horizontal_accuracy,omitempty"`
}

func (*InputMediaLocation) isInputPollMedia() {}

func (*InputMediaLocation) isInputPollOptionMedia() {}

// InputMediaPhoto maps to Telegram Bot API type "InputMediaPhoto".
type InputMediaPhoto struct {
	Type                  string          `json:"type"`
	Media                 InputFile       `json:"media"`
	Caption               string          `json:"caption,omitempty"`
	ParseMode             string          `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool            `json:"show_caption_above_media,omitempty"`
	HasSpoiler            bool            `json:"has_spoiler,omitempty"`
}

func (*InputMediaPhoto) isInputMedia() {}

func (*InputMediaPhoto) isInputPollMedia() {}

func (*InputMediaPhoto) isInputPollOptionMedia() {}

// InputMediaSticker maps to Telegram Bot API type "InputMediaSticker".
type InputMediaSticker struct {
	Type  string    `json:"type"`
	Media InputFile `json:"media"`
	Emoji string    `json:"emoji,omitempty"`
}

func (*InputMediaSticker) isInputPollOptionMedia() {}

// InputMediaVenue maps to Telegram Bot API type "InputMediaVenue".
type InputMediaVenue struct {
	Type            string  `json:"type"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	Title           string  `json:"title"`
	Address         string  `json:"address"`
	FoursquareID    string  `json:"foursquare_id,omitempty"`
	FoursquareType  string  `json:"foursquare_type,omitempty"`
	GooglePlaceID   string  `json:"google_place_id,omitempty"`
	GooglePlaceType string  `json:"google_place_type,omitempty"`
}

func (*InputMediaVenue) isInputPollMedia() {}

func (*InputMediaVenue) isInputPollOptionMedia() {}

// InputMediaVideo maps to Telegram Bot API type "InputMediaVideo".
type InputMediaVideo struct {
	Type                  string          `json:"type"`
	Media                 InputFile       `json:"media"`
	Thumbnail             InputFile       `json:"thumbnail,omitempty"`
	Cover                 InputFile       `json:"cover,omitempty"`
	StartTimestamp        int64           `json:"start_timestamp,omitempty"`
	Caption               string          `json:"caption,omitempty"`
	ParseMode             string          `json:"parse_mode,omitempty"`
	CaptionEntities       []MessageEntity `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool            `json:"show_caption_above_media,omitempty"`
	Width                 int64           `json:"width,omitempty"`
	Height                int64           `json:"height,omitempty"`
	Duration              int64           `json:"duration,omitempty"`
	SupportsStreaming     bool            `json:"supports_streaming,omitempty"`
	HasSpoiler            bool            `json:"has_spoiler,omitempty"`
}

func (*InputMediaVideo) isInputMedia() {}

func (*InputMediaVideo) isInputPollMedia() {}

func (*InputMediaVideo) isInputPollOptionMedia() {}

// InputMediaVoiceNote maps to Telegram Bot API type "InputMediaVoiceNote".
type InputMediaVoiceNote struct {
	Type            string          `json:"type"`
	Media           InputFile       `json:"media"`
	Caption         string          `json:"caption,omitempty"`
	ParseMode       string          `json:"parse_mode,omitempty"`
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	Duration        int64           `json:"duration,omitempty"`
}

// InputMessageContent is a union type in Telegram Bot API.
type InputMessageContent interface {
	isInputMessageContent()
}

// InputPaidMedia is a union type in Telegram Bot API.
type InputPaidMedia interface {
	isInputPaidMedia()
}

// InputPaidMediaLivePhoto maps to Telegram Bot API type "InputPaidMediaLivePhoto".
type InputPaidMediaLivePhoto struct {
	Type  string    `json:"type"`
	Media InputFile `json:"media"`
	Photo InputFile `json:"photo"`
}

func (*InputPaidMediaLivePhoto) isInputPaidMedia() {}

// InputPaidMediaPhoto maps to Telegram Bot API type "InputPaidMediaPhoto".
type InputPaidMediaPhoto struct {
	Type  string    `json:"type"`
	Media InputFile `json:"media"`
}

func (*InputPaidMediaPhoto) isInputPaidMedia() {}

// InputPaidMediaVideo maps to Telegram Bot API type "InputPaidMediaVideo".
type InputPaidMediaVideo struct {
	Type              string    `json:"type"`
	Media             InputFile `json:"media"`
	Thumbnail         InputFile `json:"thumbnail,omitempty"`
	Cover             InputFile `json:"cover,omitempty"`
	StartTimestamp    int64     `json:"start_timestamp,omitempty"`
	Width             int64     `json:"width,omitempty"`
	Height            int64     `json:"height,omitempty"`
	Duration          int64     `json:"duration,omitempty"`
	SupportsStreaming bool      `json:"supports_streaming,omitempty"`
}

func (*InputPaidMediaVideo) isInputPaidMedia() {}

// InputPollMedia is a union type in Telegram Bot API.
type InputPollMedia interface {
	isInputPollMedia()
}

// InputPollOption maps to Telegram Bot API type "InputPollOption".
type InputPollOption struct {
	Text          string               `json:"text"`
	TextParseMode string               `json:"text_parse_mode,omitempty"`
	TextEntities  []MessageEntity      `json:"text_entities,omitempty"`
	Media         InputPollOptionMedia `json:"media,omitempty"`
}

// InputPollOptionMedia is a union type in Telegram Bot API.
type InputPollOptionMedia interface {
	isInputPollOptionMedia()
}

// InputProfilePhoto is a union type in Telegram Bot API.
type InputProfilePhoto interface {
	isInputProfilePhoto()
}

// InputProfilePhotoAnimated maps to Telegram Bot API type "InputProfilePhotoAnimated".
type InputProfilePhotoAnimated struct {
	Type               string    `json:"type"`
	Animation          InputFile `json:"animation"`
	MainFrameTimestamp float64   `json:"main_frame_timestamp,omitempty"`
}

func (*InputProfilePhotoAnimated) isInputProfilePhoto() {}

// InputProfilePhotoStatic maps to Telegram Bot API type "InputProfilePhotoStatic".
type InputProfilePhotoStatic struct {
	Type  string    `json:"type"`
	Photo InputFile `json:"photo"`
}

func (*InputProfilePhotoStatic) isInputProfilePhoto() {}

// InputRichBlock is a union type in Telegram Bot API.
type InputRichBlock interface {
	isInputRichBlock()
}

// InputRichBlockAnchor maps to Telegram Bot API type "InputRichBlockAnchor".
type InputRichBlockAnchor struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (*InputRichBlockAnchor) isInputRichBlock() {}

// InputRichBlockAnimation maps to Telegram Bot API type "InputRichBlockAnimation".
type InputRichBlockAnimation struct {
	Type      string               `json:"type"`
	Animation *InputMediaAnimation `json:"animation"`
	Caption   *RichBlockCaption    `json:"caption,omitempty"`
}

func (*InputRichBlockAnimation) isInputRichBlock() {}

// InputRichBlockAudio maps to Telegram Bot API type "InputRichBlockAudio".
type InputRichBlockAudio struct {
	Type    string            `json:"type"`
	Audio   *InputMediaAudio  `json:"audio"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*InputRichBlockAudio) isInputRichBlock() {}

// InputRichBlockBlockQuotation maps to Telegram Bot API type "InputRichBlockBlockQuotation".
type InputRichBlockBlockQuotation struct {
	Type   string           `json:"type"`
	Blocks []InputRichBlock `json:"blocks"`
	Credit RichText         `json:"credit,omitempty"`
}

func (*InputRichBlockBlockQuotation) isInputRichBlock() {}

// InputRichBlockButtons maps to Telegram Bot API type "InputRichBlockButtons".
type InputRichBlockButtons struct {
	Type    string              `json:"type"`
	Buttons []RichMessageButton `json:"buttons"`
	Align   string              `json:"align,omitempty"`
}

func (*InputRichBlockButtons) isInputRichBlock() {}

// InputRichBlockCollage maps to Telegram Bot API type "InputRichBlockCollage".
type InputRichBlockCollage struct {
	Type    string            `json:"type"`
	Blocks  []InputRichBlock  `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*InputRichBlockCollage) isInputRichBlock() {}

// InputRichBlockDetails maps to Telegram Bot API type "InputRichBlockDetails".
type InputRichBlockDetails struct {
	Type    string           `json:"type"`
	Summary RichText         `json:"summary"`
	Blocks  []InputRichBlock `json:"blocks"`
	IsOpen  bool             `json:"is_open,omitempty"`
}

func (*InputRichBlockDetails) isInputRichBlock() {}

// InputRichBlockDivider maps to Telegram Bot API type "InputRichBlockDivider".
type InputRichBlockDivider struct {
	Type string `json:"type"`
}

func (*InputRichBlockDivider) isInputRichBlock() {}

// InputRichBlockDocument maps to Telegram Bot API type "InputRichBlockDocument".
type InputRichBlockDocument struct {
	Type     string              `json:"type"`
	Document *InputMediaDocument `json:"document"`
	Caption  *RichBlockCaption   `json:"caption,omitempty"`
}

func (*InputRichBlockDocument) isInputRichBlock() {}

// InputRichBlockExpandableBlockQuotation maps to Telegram Bot API type "InputRichBlockExpandableBlockQuotation".
type InputRichBlockExpandableBlockQuotation struct {
	Type   string   `json:"type"`
	Text   RichText `json:"text"`
	Credit RichText `json:"credit,omitempty"`
}

func (*InputRichBlockExpandableBlockQuotation) isInputRichBlock() {}

// InputRichBlockFooter maps to Telegram Bot API type "InputRichBlockFooter".
type InputRichBlockFooter struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*InputRichBlockFooter) isInputRichBlock() {}

// InputRichBlockList maps to Telegram Bot API type "InputRichBlockList".
type InputRichBlockList struct {
	Type  string                   `json:"type"`
	Items []InputRichBlockListItem `json:"items"`
}

func (*InputRichBlockList) isInputRichBlock() {}

// InputRichBlockListItem maps to Telegram Bot API type "InputRichBlockListItem".
type InputRichBlockListItem struct {
	Blocks      []InputRichBlock `json:"blocks"`
	HasCheckbox bool             `json:"has_checkbox,omitempty"`
	IsChecked   bool             `json:"is_checked,omitempty"`
	Value       int64            `json:"value,omitempty"`
	Type        string           `json:"type,omitempty"`
}

// InputRichBlockMap maps to Telegram Bot API type "InputRichBlockMap".
type InputRichBlockMap struct {
	Type     string            `json:"type"`
	Location *Location         `json:"location"`
	Zoom     int64             `json:"zoom,omitempty"`
	Width    int64             `json:"width,omitempty"`
	Height   int64             `json:"height,omitempty"`
	Caption  *RichBlockCaption `json:"caption,omitempty"`
}

func (*InputRichBlockMap) isInputRichBlock() {}

// InputRichBlockMathematicalExpression maps to Telegram Bot API type "InputRichBlockMathematicalExpression".
type InputRichBlockMathematicalExpression struct {
	Type       string `json:"type"`
	Expression string `json:"expression"`
}

func (*InputRichBlockMathematicalExpression) isInputRichBlock() {}

// InputRichBlockParagraph maps to Telegram Bot API type "InputRichBlockParagraph".
type InputRichBlockParagraph struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*InputRichBlockParagraph) isInputRichBlock() {}

// InputRichBlockPhoto maps to Telegram Bot API type "InputRichBlockPhoto".
type InputRichBlockPhoto struct {
	Type    string            `json:"type"`
	Photo   *InputMediaPhoto  `json:"photo"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*InputRichBlockPhoto) isInputRichBlock() {}

// InputRichBlockPreformatted maps to Telegram Bot API type "InputRichBlockPreformatted".
type InputRichBlockPreformatted struct {
	Type     string   `json:"type"`
	Text     RichText `json:"text"`
	Language string   `json:"language,omitempty"`
}

func (*InputRichBlockPreformatted) isInputRichBlock() {}

// InputRichBlockPullQuotation maps to Telegram Bot API type "InputRichBlockPullQuotation".
type InputRichBlockPullQuotation struct {
	Type   string   `json:"type"`
	Text   RichText `json:"text"`
	Credit RichText `json:"credit,omitempty"`
}

func (*InputRichBlockPullQuotation) isInputRichBlock() {}

// InputRichBlockSectionHeading maps to Telegram Bot API type "InputRichBlockSectionHeading".
type InputRichBlockSectionHeading struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
	Size int64    `json:"size"`
}

func (*InputRichBlockSectionHeading) isInputRichBlock() {}

// InputRichBlockSlideshow maps to Telegram Bot API type "InputRichBlockSlideshow".
type InputRichBlockSlideshow struct {
	Type    string            `json:"type"`
	Blocks  []InputRichBlock  `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*InputRichBlockSlideshow) isInputRichBlock() {}

// InputRichBlockTable maps to Telegram Bot API type "InputRichBlockTable".
type InputRichBlockTable struct {
	Type       string                 `json:"type"`
	Cells      [][]RichBlockTableCell `json:"cells"`
	IsBordered bool                   `json:"is_bordered,omitempty"`
	IsStriped  bool                   `json:"is_striped,omitempty"`
	IsCompact  bool                   `json:"is_compact,omitempty"`
	Caption    RichText               `json:"caption,omitempty"`
}

func (*InputRichBlockTable) isInputRichBlock() {}

// InputRichBlockThinking maps to Telegram Bot API type "InputRichBlockThinking".
type InputRichBlockThinking struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*InputRichBlockThinking) isInputRichBlock() {}

// InputRichBlockVideo maps to Telegram Bot API type "InputRichBlockVideo".
type InputRichBlockVideo struct {
	Type    string            `json:"type"`
	Video   *InputMediaVideo  `json:"video"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*InputRichBlockVideo) isInputRichBlock() {}

// InputRichBlockVoiceNote maps to Telegram Bot API type "InputRichBlockVoiceNote".
type InputRichBlockVoiceNote struct {
	Type      string               `json:"type"`
	VoiceNote *InputMediaVoiceNote `json:"voice_note"`
	Caption   *RichBlockCaption    `json:"caption,omitempty"`
}

func (*InputRichBlockVoiceNote) isInputRichBlock() {}

// InputRichMessage maps to Telegram Bot API type "InputRichMessage".
type InputRichMessage struct {
	Blocks              []InputRichBlock        `json:"blocks,omitempty"`
	Html                string                  `json:"html,omitempty"`
	Markdown            string                  `json:"markdown,omitempty"`
	Media               []InputRichMessageMedia `json:"media,omitempty"`
	IsRtl               bool                    `json:"is_rtl,omitempty"`
	SkipEntityDetection bool                    `json:"skip_entity_detection,omitempty"`
}

// InputRichMessageContent maps to Telegram Bot API type "InputRichMessageContent".
type InputRichMessageContent struct {
	RichMessage *InputRichMessage `json:"rich_message"`
}

func (*InputRichMessageContent) isInputMessageContent() {}

// InputRichMessageMedia maps to Telegram Bot API type "InputRichMessageMedia".
type InputRichMessageMedia struct {
	ID    string `json:"id"`
	Media any    `json:"media"`
}

// InputSticker maps to Telegram Bot API type "InputSticker".
type InputSticker struct {
	Sticker      InputFile     `json:"sticker"`
	Format       string        `json:"format"`
	EmojiList    []string      `json:"emoji_list"`
	MaskPosition *MaskPosition `json:"mask_position,omitempty"`
	Keywords     []string      `json:"keywords,omitempty"`
}

// InputStoryContent is a union type in Telegram Bot API.
type InputStoryContent interface {
	isInputStoryContent()
}

// InputStoryContentPhoto maps to Telegram Bot API type "InputStoryContentPhoto".
type InputStoryContentPhoto struct {
	Type  string    `json:"type"`
	Photo InputFile `json:"photo"`
}

func (*InputStoryContentPhoto) isInputStoryContent() {}

// InputStoryContentVideo maps to Telegram Bot API type "InputStoryContentVideo".
type InputStoryContentVideo struct {
	Type                string    `json:"type"`
	Video               InputFile `json:"video"`
	Duration            float64   `json:"duration,omitempty"`
	CoverFrameTimestamp float64   `json:"cover_frame_timestamp,omitempty"`
	IsAnimation         bool      `json:"is_animation,omitempty"`
}

func (*InputStoryContentVideo) isInputStoryContent() {}

// InputTextMessageContent maps to Telegram Bot API type "InputTextMessageContent".
type InputTextMessageContent struct {
	MessageText        string              `json:"message_text"`
	ParseMode          string              `json:"parse_mode,omitempty"`
	Entities           []MessageEntity     `json:"entities,omitempty"`
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
}

func (*InputTextMessageContent) isInputMessageContent() {}

// InputVenueMessageContent maps to Telegram Bot API type "InputVenueMessageContent".
type InputVenueMessageContent struct {
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	Title           string  `json:"title"`
	Address         string  `json:"address"`
	FoursquareID    string  `json:"foursquare_id,omitempty"`
	FoursquareType  string  `json:"foursquare_type,omitempty"`
	GooglePlaceID   string  `json:"google_place_id,omitempty"`
	GooglePlaceType string  `json:"google_place_type,omitempty"`
}

func (*InputVenueMessageContent) isInputMessageContent() {}

// Invoice maps to Telegram Bot API type "Invoice".
type Invoice struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	StartParameter string `json:"start_parameter"`
	Currency       string `json:"currency"`
	TotalAmount    int64  `json:"total_amount"`
}

// KeyboardButton maps to Telegram Bot API type "KeyboardButton".
type KeyboardButton struct {
	Text              string                           `json:"text"`
	IconCustomEmojiID string                           `json:"icon_custom_emoji_id,omitempty"`
	Style             string                           `json:"style,omitempty"`
	RequestUsers      *KeyboardButtonRequestUsers      `json:"request_users,omitempty"`
	RequestChat       *KeyboardButtonRequestChat       `json:"request_chat,omitempty"`
	RequestManagedBot *KeyboardButtonRequestManagedBot `json:"request_managed_bot,omitempty"`
	RequestContact    bool                             `json:"request_contact,omitempty"`
	RequestLocation   bool                             `json:"request_location,omitempty"`
	RequestPoll       *KeyboardButtonPollType          `json:"request_poll,omitempty"`
	WebApp            *WebAppInfo                      `json:"web_app,omitempty"`
}

// KeyboardButtonPollType maps to Telegram Bot API type "KeyboardButtonPollType".
type KeyboardButtonPollType struct {
	Type string `json:"type,omitempty"`
}

// KeyboardButtonRequestChat maps to Telegram Bot API type "KeyboardButtonRequestChat".
type KeyboardButtonRequestChat struct {
	RequestID               int64                    `json:"request_id"`
	ChatIsChannel           bool                     `json:"chat_is_channel"`
	ChatIsForum             bool                     `json:"chat_is_forum,omitempty"`
	ChatHasUsername         bool                     `json:"chat_has_username,omitempty"`
	ChatIsCreated           bool                     `json:"chat_is_created,omitempty"`
	UserAdministratorRights *ChatAdministratorRights `json:"user_administrator_rights,omitempty"`
	BotAdministratorRights  *ChatAdministratorRights `json:"bot_administrator_rights,omitempty"`
	BotIsMember             bool                     `json:"bot_is_member,omitempty"`
	RequestTitle            bool                     `json:"request_title,omitempty"`
	RequestUsername         bool                     `json:"request_username,omitempty"`
	RequestPhoto            bool                     `json:"request_photo,omitempty"`
}

// KeyboardButtonRequestManagedBot maps to Telegram Bot API type "KeyboardButtonRequestManagedBot".
type KeyboardButtonRequestManagedBot struct {
	RequestID         int64  `json:"request_id"`
	SuggestedName     string `json:"suggested_name,omitempty"`
	SuggestedUsername string `json:"suggested_username,omitempty"`
}

// KeyboardButtonRequestUsers maps to Telegram Bot API type "KeyboardButtonRequestUsers".
type KeyboardButtonRequestUsers struct {
	RequestID       int64 `json:"request_id"`
	UserIsBot       bool  `json:"user_is_bot,omitempty"`
	UserIsPremium   bool  `json:"user_is_premium,omitempty"`
	MaxQuantity     int64 `json:"max_quantity,omitempty"`
	RequestName     bool  `json:"request_name,omitempty"`
	RequestUsername bool  `json:"request_username,omitempty"`
	RequestPhoto    bool  `json:"request_photo,omitempty"`
}

// LabeledPrice maps to Telegram Bot API type "LabeledPrice".
type LabeledPrice struct {
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
}

// Link maps to Telegram Bot API type "Link".
type Link struct {
	URL string `json:"url"`
}

// LinkPreviewOptions maps to Telegram Bot API type "LinkPreviewOptions".
type LinkPreviewOptions struct {
	IsDisabled       bool   `json:"is_disabled,omitempty"`
	URL              string `json:"url,omitempty"`
	PreferSmallMedia bool   `json:"prefer_small_media,omitempty"`
	PreferLargeMedia bool   `json:"prefer_large_media,omitempty"`
	ShowAboveText    bool   `json:"show_above_text,omitempty"`
}

// LivePhoto maps to Telegram Bot API type "LivePhoto".
type LivePhoto struct {
	Photo        []PhotoSize `json:"photo,omitempty"`
	FileID       string      `json:"file_id"`
	FileUniqueID string      `json:"file_unique_id"`
	Width        int64       `json:"width"`
	Height       int64       `json:"height"`
	Duration     int64       `json:"duration"`
	MimeType     string      `json:"mime_type,omitempty"`
	FileSize     int64       `json:"file_size,omitempty"`
}

// Location maps to Telegram Bot API type "Location".
type Location struct {
	Latitude             float64 `json:"latitude"`
	Longitude            float64 `json:"longitude"`
	HorizontalAccuracy   float64 `json:"horizontal_accuracy,omitempty"`
	LivePeriod           int64   `json:"live_period,omitempty"`
	Heading              int64   `json:"heading,omitempty"`
	ProximityAlertRadius int64   `json:"proximity_alert_radius,omitempty"`
}

// LocationAddress maps to Telegram Bot API type "LocationAddress".
type LocationAddress struct {
	CountryCode string `json:"country_code"`
	State       string `json:"state,omitempty"`
	City        string `json:"city,omitempty"`
	Street      string `json:"street,omitempty"`
}

// LoginUrl maps to Telegram Bot API type "LoginUrl".
type LoginUrl struct {
	URL                string `json:"url"`
	ForwardText        string `json:"forward_text,omitempty"`
	BotUsername        string `json:"bot_username,omitempty"`
	RequestWriteAccess bool   `json:"request_write_access,omitempty"`
}

// ManagedBotCreated maps to Telegram Bot API type "ManagedBotCreated".
type ManagedBotCreated struct {
	Bot *User `json:"bot"`
}

// ManagedBotUpdated maps to Telegram Bot API type "ManagedBotUpdated".
type ManagedBotUpdated struct {
	User *User `json:"user"`
	Bot  *User `json:"bot"`
}

// MaskPosition maps to Telegram Bot API type "MaskPosition".
type MaskPosition struct {
	Point  string  `json:"point"`
	XShift float64 `json:"x_shift"`
	YShift float64 `json:"y_shift"`
	Scale  float64 `json:"scale"`
}

// MaybeInaccessibleMessage is a union type in Telegram Bot API.
type MaybeInaccessibleMessage interface {
	isMaybeInaccessibleMessage()
}

// MenuButton is a union type in Telegram Bot API.
type MenuButton interface {
	isMenuButton()
}

// MenuButtonCommands maps to Telegram Bot API type "MenuButtonCommands".
type MenuButtonCommands struct {
	Type string `json:"type"`
}

func (*MenuButtonCommands) isMenuButton() {}

// MenuButtonDefault maps to Telegram Bot API type "MenuButtonDefault".
type MenuButtonDefault struct {
	Type string `json:"type"`
}

func (*MenuButtonDefault) isMenuButton() {}

// MenuButtonWebApp maps to Telegram Bot API type "MenuButtonWebApp".
type MenuButtonWebApp struct {
	Type   string      `json:"type"`
	Text   string      `json:"text"`
	WebApp *WebAppInfo `json:"web_app"`
}

func (*MenuButtonWebApp) isMenuButton() {}

// Message maps to Telegram Bot API type "Message".
type Message struct {
	MessageID                     int64                          `json:"message_id"`
	MessageThreadID               int64                          `json:"message_thread_id,omitempty"`
	DirectMessagesTopic           *DirectMessagesTopic           `json:"direct_messages_topic,omitempty"`
	From                          *User                          `json:"from,omitempty"`
	SenderChat                    *Chat                          `json:"sender_chat,omitempty"`
	SenderBoostCount              int64                          `json:"sender_boost_count,omitempty"`
	SenderBusinessBot             *User                          `json:"sender_business_bot,omitempty"`
	SenderTag                     string                         `json:"sender_tag,omitempty"`
	ReceiverUser                  *User                          `json:"receiver_user,omitempty"`
	EphemeralMessageID            int64                          `json:"ephemeral_message_id,omitempty"`
	Date                          int64                          `json:"date"`
	GuestQueryID                  string                         `json:"guest_query_id,omitempty"`
	BusinessConnectionID          string                         `json:"business_connection_id,omitempty"`
	Chat                          *Chat                          `json:"chat"`
	ForwardOrigin                 MessageOrigin                  `json:"forward_origin,omitempty"`
	IsTopicMessage                bool                           `json:"is_topic_message,omitempty"`
	IsAutomaticForward            bool                           `json:"is_automatic_forward,omitempty"`
	ReplyToMessage                *Message                       `json:"reply_to_message,omitempty"`
	ExternalReply                 *ExternalReplyInfo             `json:"external_reply,omitempty"`
	Quote                         *TextQuote                     `json:"quote,omitempty"`
	ReplyToStory                  *Story                         `json:"reply_to_story,omitempty"`
	ReplyToChecklistTaskID        int64                          `json:"reply_to_checklist_task_id,omitempty"`
	ReplyToPollOptionID           string                         `json:"reply_to_poll_option_id,omitempty"`
	ViaBot                        *User                          `json:"via_bot,omitempty"`
	GuestBotCallerUser            *User                          `json:"guest_bot_caller_user,omitempty"`
	GuestBotCallerChat            *Chat                          `json:"guest_bot_caller_chat,omitempty"`
	EditDate                      int64                          `json:"edit_date,omitempty"`
	HasProtectedContent           bool                           `json:"has_protected_content,omitempty"`
	IsFromOffline                 bool                           `json:"is_from_offline,omitempty"`
	IsPaidPost                    bool                           `json:"is_paid_post,omitempty"`
	MediaGroupID                  string                         `json:"media_group_id,omitempty"`
	AuthorSignature               string                         `json:"author_signature,omitempty"`
	PaidStarCount                 int64                          `json:"paid_star_count,omitempty"`
	Text                          string                         `json:"text,omitempty"`
	Entities                      []MessageEntity                `json:"entities,omitempty"`
	LinkPreviewOptions            *LinkPreviewOptions            `json:"link_preview_options,omitempty"`
	SuggestedPostInfo             *SuggestedPostInfo             `json:"suggested_post_info,omitempty"`
	EffectID                      string                         `json:"effect_id,omitempty"`
	RichMessage                   *RichMessage                   `json:"rich_message,omitempty"`
	Animation                     *Animation                     `json:"animation,omitempty"`
	Audio                         *Audio                         `json:"audio,omitempty"`
	Document                      *Document                      `json:"document,omitempty"`
	LivePhoto                     *LivePhoto                     `json:"live_photo,omitempty"`
	PaidMedia                     *PaidMediaInfo                 `json:"paid_media,omitempty"`
	Photo                         []PhotoSize                    `json:"photo,omitempty"`
	Sticker                       *Sticker                       `json:"sticker,omitempty"`
	Story                         *Story                         `json:"story,omitempty"`
	Video                         *Video                         `json:"video,omitempty"`
	VideoNote                     *VideoNote                     `json:"video_note,omitempty"`
	Voice                         *Voice                         `json:"voice,omitempty"`
	Caption                       string                         `json:"caption,omitempty"`
	CaptionEntities               []MessageEntity                `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia         bool                           `json:"show_caption_above_media,omitempty"`
	HasMediaSpoiler               bool                           `json:"has_media_spoiler,omitempty"`
	Checklist                     *Checklist                     `json:"checklist,omitempty"`
	Contact                       *Contact                       `json:"contact,omitempty"`
	Dice                          *Dice                          `json:"dice,omitempty"`
	Game                          *Game                          `json:"game,omitempty"`
	Poll                          *Poll                          `json:"poll,omitempty"`
	Venue                         *Venue                         `json:"venue,omitempty"`
	Location                      *Location                      `json:"location,omitempty"`
	NewChatMembers                []User                         `json:"new_chat_members,omitempty"`
	LeftChatMember                *User                          `json:"left_chat_member,omitempty"`
	ChatOwnerLeft                 *ChatOwnerLeft                 `json:"chat_owner_left,omitempty"`
	ChatOwnerChanged              *ChatOwnerChanged              `json:"chat_owner_changed,omitempty"`
	NewChatTitle                  string                         `json:"new_chat_title,omitempty"`
	NewChatPhoto                  []PhotoSize                    `json:"new_chat_photo,omitempty"`
	DeleteChatPhoto               bool                           `json:"delete_chat_photo,omitempty"`
	GroupChatCreated              bool                           `json:"group_chat_created,omitempty"`
	SupergroupChatCreated         bool                           `json:"supergroup_chat_created,omitempty"`
	ChannelChatCreated            bool                           `json:"channel_chat_created,omitempty"`
	MessageAutoDeleteTimerChanged *MessageAutoDeleteTimerChanged `json:"message_auto_delete_timer_changed,omitempty"`
	MigrateToChatID               int64                          `json:"migrate_to_chat_id,omitempty"`
	MigrateFromChatID             int64                          `json:"migrate_from_chat_id,omitempty"`
	PinnedMessage                 MaybeInaccessibleMessage       `json:"pinned_message,omitempty"`
	Invoice                       *Invoice                       `json:"invoice,omitempty"`
	SuccessfulPayment             *SuccessfulPayment             `json:"successful_payment,omitempty"`
	RefundedPayment               *RefundedPayment               `json:"refunded_payment,omitempty"`
	UsersShared                   *UsersShared                   `json:"users_shared,omitempty"`
	ChatShared                    *ChatShared                    `json:"chat_shared,omitempty"`
	Gift                          *GiftInfo                      `json:"gift,omitempty"`
	UniqueGift                    *UniqueGiftInfo                `json:"unique_gift,omitempty"`
	GiftUpgradeSent               *GiftInfo                      `json:"gift_upgrade_sent,omitempty"`
	ConnectedWebsite              string                         `json:"connected_website,omitempty"`
	WriteAccessAllowed            *WriteAccessAllowed            `json:"write_access_allowed,omitempty"`
	PassportData                  *PassportData                  `json:"passport_data,omitempty"`
	ProximityAlertTriggered       *ProximityAlertTriggered       `json:"proximity_alert_triggered,omitempty"`
	BoostAdded                    *ChatBoostAdded                `json:"boost_added,omitempty"`
	ChatBackgroundSet             *ChatBackground                `json:"chat_background_set,omitempty"`
	ChecklistTasksDone            *ChecklistTasksDone            `json:"checklist_tasks_done,omitempty"`
	ChecklistTasksAdded           *ChecklistTasksAdded           `json:"checklist_tasks_added,omitempty"`
	CommunityChatAdded            *CommunityChatAdded            `json:"community_chat_added,omitempty"`
	CommunityChatJoined           *CommunityChatJoined           `json:"community_chat_joined,omitempty"`
	CommunityChatRemoved          *CommunityChatRemoved          `json:"community_chat_removed,omitempty"`
	DirectMessagePriceChanged     *DirectMessagePriceChanged     `json:"direct_message_price_changed,omitempty"`
	ForumTopicCreated             *ForumTopicCreated             `json:"forum_topic_created,omitempty"`
	ForumTopicEdited              *ForumTopicEdited              `json:"forum_topic_edited,omitempty"`
	ForumTopicClosed              *ForumTopicClosed              `json:"forum_topic_closed,omitempty"`
	ForumTopicReopened            *ForumTopicReopened            `json:"forum_topic_reopened,omitempty"`
	GeneralForumTopicHidden       *GeneralForumTopicHidden       `json:"general_forum_topic_hidden,omitempty"`
	GeneralForumTopicUnhidden     *GeneralForumTopicUnhidden     `json:"general_forum_topic_unhidden,omitempty"`
	GiveawayCreated               *GiveawayCreated               `json:"giveaway_created,omitempty"`
	Giveaway                      *Giveaway                      `json:"giveaway,omitempty"`
	GiveawayWinners               *GiveawayWinners               `json:"giveaway_winners,omitempty"`
	GiveawayCompleted             *GiveawayCompleted             `json:"giveaway_completed,omitempty"`
	ManagedBotCreated             *ManagedBotCreated             `json:"managed_bot_created,omitempty"`
	PaidMessagePriceChanged       *PaidMessagePriceChanged       `json:"paid_message_price_changed,omitempty"`
	PollOptionAdded               *PollOptionAdded               `json:"poll_option_added,omitempty"`
	PollOptionDeleted             *PollOptionDeleted             `json:"poll_option_deleted,omitempty"`
	SuggestedPostApproved         *SuggestedPostApproved         `json:"suggested_post_approved,omitempty"`
	SuggestedPostApprovalFailed   *SuggestedPostApprovalFailed   `json:"suggested_post_approval_failed,omitempty"`
	SuggestedPostDeclined         *SuggestedPostDeclined         `json:"suggested_post_declined,omitempty"`
	SuggestedPostPaid             *SuggestedPostPaid             `json:"suggested_post_paid,omitempty"`
	SuggestedPostRefunded         *SuggestedPostRefunded         `json:"suggested_post_refunded,omitempty"`
	VideoChatScheduled            *VideoChatScheduled            `json:"video_chat_scheduled,omitempty"`
	VideoChatStarted              *VideoChatStarted              `json:"video_chat_started,omitempty"`
	VideoChatEnded                *VideoChatEnded                `json:"video_chat_ended,omitempty"`
	VideoChatParticipantsInvited  *VideoChatParticipantsInvited  `json:"video_chat_participants_invited,omitempty"`
	WebAppData                    *WebAppData                    `json:"web_app_data,omitempty"`
	ReplyMarkup                   *InlineKeyboardMarkup          `json:"reply_markup,omitempty"`
}

func (*Message) isMaybeInaccessibleMessage() {}

// MessageAutoDeleteTimerChanged maps to Telegram Bot API type "MessageAutoDeleteTimerChanged".
type MessageAutoDeleteTimerChanged struct {
	MessageAutoDeleteTime int64 `json:"message_auto_delete_time"`
}

// MessageEntity maps to Telegram Bot API type "MessageEntity".
type MessageEntity struct {
	Type           string `json:"type"`
	Offset         int64  `json:"offset"`
	Length         int64  `json:"length"`
	URL            string `json:"url,omitempty"`
	User           *User  `json:"user,omitempty"`
	Language       string `json:"language,omitempty"`
	CustomEmojiID  string `json:"custom_emoji_id,omitempty"`
	UnixTime       int64  `json:"unix_time,omitempty"`
	DateTimeFormat string `json:"date_time_format,omitempty"`
}

// MessageGenerationStopped maps to Telegram Bot API type "MessageGenerationStopped".
type MessageGenerationStopped struct {
	Chat            *Chat `json:"chat"`
	MessageThreadID int64 `json:"message_thread_id,omitempty"`
	DraftID         int64 `json:"draft_id"`
}

// MessageId maps to Telegram Bot API type "MessageId".
type MessageId struct {
	MessageID int64 `json:"message_id"`
}

// MessageOrigin is a union type in Telegram Bot API.
type MessageOrigin interface {
	isMessageOrigin()
}

// MessageOriginChannel maps to Telegram Bot API type "MessageOriginChannel".
type MessageOriginChannel struct {
	Type            string `json:"type"`
	Date            int64  `json:"date"`
	Chat            *Chat  `json:"chat"`
	MessageID       int64  `json:"message_id"`
	AuthorSignature string `json:"author_signature,omitempty"`
}

func (*MessageOriginChannel) isMessageOrigin() {}

// MessageOriginChat maps to Telegram Bot API type "MessageOriginChat".
type MessageOriginChat struct {
	Type            string `json:"type"`
	Date            int64  `json:"date"`
	SenderChat      *Chat  `json:"sender_chat"`
	AuthorSignature string `json:"author_signature,omitempty"`
}

func (*MessageOriginChat) isMessageOrigin() {}

// MessageOriginHiddenUser maps to Telegram Bot API type "MessageOriginHiddenUser".
type MessageOriginHiddenUser struct {
	Type           string `json:"type"`
	Date           int64  `json:"date"`
	SenderUserName string `json:"sender_user_name"`
}

func (*MessageOriginHiddenUser) isMessageOrigin() {}

// MessageOriginUser maps to Telegram Bot API type "MessageOriginUser".
type MessageOriginUser struct {
	Type       string `json:"type"`
	Date       int64  `json:"date"`
	SenderUser *User  `json:"sender_user"`
}

func (*MessageOriginUser) isMessageOrigin() {}

// MessageReactionCountUpdated maps to Telegram Bot API type "MessageReactionCountUpdated".
type MessageReactionCountUpdated struct {
	Chat      *Chat           `json:"chat"`
	MessageID int64           `json:"message_id"`
	Date      int64           `json:"date"`
	Reactions []ReactionCount `json:"reactions"`
}

// MessageReactionUpdated maps to Telegram Bot API type "MessageReactionUpdated".
type MessageReactionUpdated struct {
	Chat        *Chat          `json:"chat"`
	MessageID   int64          `json:"message_id"`
	User        *User          `json:"user,omitempty"`
	ActorChat   *Chat          `json:"actor_chat,omitempty"`
	Date        int64          `json:"date"`
	OldReaction []ReactionType `json:"old_reaction"`
	NewReaction []ReactionType `json:"new_reaction"`
}

// OrderInfo maps to Telegram Bot API type "OrderInfo".
type OrderInfo struct {
	Name            string           `json:"name,omitempty"`
	PhoneNumber     string           `json:"phone_number,omitempty"`
	Email           string           `json:"email,omitempty"`
	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
}

// OwnedGift is a union type in Telegram Bot API.
type OwnedGift interface {
	isOwnedGift()
}

// OwnedGiftRegular maps to Telegram Bot API type "OwnedGiftRegular".
type OwnedGiftRegular struct {
	Type                    string          `json:"type"`
	Gift                    *Gift           `json:"gift"`
	OwnedGiftID             string          `json:"owned_gift_id,omitempty"`
	SenderUser              *User           `json:"sender_user,omitempty"`
	SendDate                int64           `json:"send_date"`
	Text                    string          `json:"text,omitempty"`
	Entities                []MessageEntity `json:"entities,omitempty"`
	IsPrivate               bool            `json:"is_private,omitempty"`
	IsSaved                 bool            `json:"is_saved,omitempty"`
	CanBeUpgraded           bool            `json:"can_be_upgraded,omitempty"`
	WasRefunded             bool            `json:"was_refunded,omitempty"`
	ConvertStarCount        int64           `json:"convert_star_count,omitempty"`
	PrepaidUpgradeStarCount int64           `json:"prepaid_upgrade_star_count,omitempty"`
	IsUpgradeSeparate       bool            `json:"is_upgrade_separate,omitempty"`
	UniqueGiftNumber        int64           `json:"unique_gift_number,omitempty"`
}

func (*OwnedGiftRegular) isOwnedGift() {}

// OwnedGiftUnique maps to Telegram Bot API type "OwnedGiftUnique".
type OwnedGiftUnique struct {
	Type              string      `json:"type"`
	Gift              *UniqueGift `json:"gift"`
	OwnedGiftID       string      `json:"owned_gift_id,omitempty"`
	SenderUser        *User       `json:"sender_user,omitempty"`
	SendDate          int64       `json:"send_date"`
	IsSaved           bool        `json:"is_saved,omitempty"`
	CanBeTransferred  bool        `json:"can_be_transferred,omitempty"`
	TransferStarCount int64       `json:"transfer_star_count,omitempty"`
	NextTransferDate  int64       `json:"next_transfer_date,omitempty"`
}

func (*OwnedGiftUnique) isOwnedGift() {}

// OwnedGifts maps to Telegram Bot API type "OwnedGifts".
type OwnedGifts struct {
	TotalCount int64       `json:"total_count"`
	Gifts      []OwnedGift `json:"gifts"`
	NextOffset string      `json:"next_offset,omitempty"`
}

// PaidMedia is a union type in Telegram Bot API.
type PaidMedia interface {
	isPaidMedia()
}

// PaidMediaInfo maps to Telegram Bot API type "PaidMediaInfo".
type PaidMediaInfo struct {
	StarCount int64       `json:"star_count"`
	PaidMedia []PaidMedia `json:"paid_media"`
}

// PaidMediaLivePhoto maps to Telegram Bot API type "PaidMediaLivePhoto".
type PaidMediaLivePhoto struct {
	Type      string     `json:"type"`
	LivePhoto *LivePhoto `json:"live_photo"`
}

func (*PaidMediaLivePhoto) isPaidMedia() {}

// PaidMediaPhoto maps to Telegram Bot API type "PaidMediaPhoto".
type PaidMediaPhoto struct {
	Type  string      `json:"type"`
	Photo []PhotoSize `json:"photo"`
}

func (*PaidMediaPhoto) isPaidMedia() {}

// PaidMediaPreview maps to Telegram Bot API type "PaidMediaPreview".
type PaidMediaPreview struct {
	Type     string `json:"type"`
	Width    int64  `json:"width,omitempty"`
	Height   int64  `json:"height,omitempty"`
	Duration int64  `json:"duration,omitempty"`
}

func (*PaidMediaPreview) isPaidMedia() {}

// PaidMediaPurchased maps to Telegram Bot API type "PaidMediaPurchased".
type PaidMediaPurchased struct {
	From             *User  `json:"from"`
	PaidMediaPayload string `json:"paid_media_payload"`
}

// PaidMediaVideo maps to Telegram Bot API type "PaidMediaVideo".
type PaidMediaVideo struct {
	Type  string `json:"type"`
	Video *Video `json:"video"`
}

func (*PaidMediaVideo) isPaidMedia() {}

// PaidMessagePriceChanged maps to Telegram Bot API type "PaidMessagePriceChanged".
type PaidMessagePriceChanged struct {
	PaidMessageStarCount int64 `json:"paid_message_star_count"`
}

// PassportData maps to Telegram Bot API type "PassportData".
type PassportData struct {
	Data        []EncryptedPassportElement `json:"data"`
	Credentials *EncryptedCredentials      `json:"credentials"`
}

// PassportElementError is a union type in Telegram Bot API.
type PassportElementError interface {
	isPassportElementError()
}

// PassportElementErrorDataField maps to Telegram Bot API type "PassportElementErrorDataField".
type PassportElementErrorDataField struct {
	Source    string `json:"source"`
	Type      string `json:"type"`
	FieldName string `json:"field_name"`
	DataHash  string `json:"data_hash"`
	Message   string `json:"message"`
}

func (*PassportElementErrorDataField) isPassportElementError() {}

// PassportElementErrorFile maps to Telegram Bot API type "PassportElementErrorFile".
type PassportElementErrorFile struct {
	Source   string `json:"source"`
	Type     string `json:"type"`
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
}

func (*PassportElementErrorFile) isPassportElementError() {}

// PassportElementErrorFiles maps to Telegram Bot API type "PassportElementErrorFiles".
type PassportElementErrorFiles struct {
	Source     string   `json:"source"`
	Type       string   `json:"type"`
	FileHashes []string `json:"file_hashes"`
	Message    string   `json:"message"`
}

func (*PassportElementErrorFiles) isPassportElementError() {}

// PassportElementErrorFrontSide maps to Telegram Bot API type "PassportElementErrorFrontSide".
type PassportElementErrorFrontSide struct {
	Source   string `json:"source"`
	Type     string `json:"type"`
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
}

func (*PassportElementErrorFrontSide) isPassportElementError() {}

// PassportElementErrorReverseSide maps to Telegram Bot API type "PassportElementErrorReverseSide".
type PassportElementErrorReverseSide struct {
	Source   string `json:"source"`
	Type     string `json:"type"`
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
}

func (*PassportElementErrorReverseSide) isPassportElementError() {}

// PassportElementErrorSelfie maps to Telegram Bot API type "PassportElementErrorSelfie".
type PassportElementErrorSelfie struct {
	Source   string `json:"source"`
	Type     string `json:"type"`
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
}

func (*PassportElementErrorSelfie) isPassportElementError() {}

// PassportElementErrorTranslationFile maps to Telegram Bot API type "PassportElementErrorTranslationFile".
type PassportElementErrorTranslationFile struct {
	Source   string `json:"source"`
	Type     string `json:"type"`
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
}

func (*PassportElementErrorTranslationFile) isPassportElementError() {}

// PassportElementErrorTranslationFiles maps to Telegram Bot API type "PassportElementErrorTranslationFiles".
type PassportElementErrorTranslationFiles struct {
	Source     string   `json:"source"`
	Type       string   `json:"type"`
	FileHashes []string `json:"file_hashes"`
	Message    string   `json:"message"`
}

func (*PassportElementErrorTranslationFiles) isPassportElementError() {}

// PassportElementErrorUnspecified maps to Telegram Bot API type "PassportElementErrorUnspecified".
type PassportElementErrorUnspecified struct {
	Source      string `json:"source"`
	Type        string `json:"type"`
	ElementHash string `json:"element_hash"`
	Message     string `json:"message"`
}

func (*PassportElementErrorUnspecified) isPassportElementError() {}

// PassportFile maps to Telegram Bot API type "PassportFile".
type PassportFile struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	FileSize     int64  `json:"file_size"`
	FileDate     int64  `json:"file_date"`
}

// PhotoSize maps to Telegram Bot API type "PhotoSize".
type PhotoSize struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	Width        int64  `json:"width"`
	Height       int64  `json:"height"`
	FileSize     int64  `json:"file_size,omitempty"`
}

// Poll maps to Telegram Bot API type "Poll".
type Poll struct {
	ID                    string          `json:"id"`
	Question              string          `json:"question"`
	QuestionEntities      []MessageEntity `json:"question_entities,omitempty"`
	Options               []PollOption    `json:"options"`
	TotalVoterCount       int64           `json:"total_voter_count"`
	IsClosed              bool            `json:"is_closed"`
	IsAnonymous           bool            `json:"is_anonymous"`
	Type                  string          `json:"type"`
	AllowsMultipleAnswers bool            `json:"allows_multiple_answers"`
	AllowsRevoting        bool            `json:"allows_revoting"`
	MembersOnly           bool            `json:"members_only"`
	CountryCodes          []string        `json:"country_codes,omitempty"`
	CorrectOptionIds      []int64         `json:"correct_option_ids,omitempty"`
	Explanation           string          `json:"explanation,omitempty"`
	ExplanationEntities   []MessageEntity `json:"explanation_entities,omitempty"`
	ExplanationMedia      *PollMedia      `json:"explanation_media,omitempty"`
	OpenPeriod            int64           `json:"open_period,omitempty"`
	CloseDate             int64           `json:"close_date,omitempty"`
	Description           string          `json:"description,omitempty"`
	DescriptionEntities   []MessageEntity `json:"description_entities,omitempty"`
	Media                 *PollMedia      `json:"media,omitempty"`
}

// PollAnswer maps to Telegram Bot API type "PollAnswer".
type PollAnswer struct {
	PollID              string   `json:"poll_id"`
	VoterChat           *Chat    `json:"voter_chat,omitempty"`
	User                *User    `json:"user,omitempty"`
	OptionIds           []int64  `json:"option_ids"`
	OptionPersistentIds []string `json:"option_persistent_ids"`
}

// PollMedia maps to Telegram Bot API type "PollMedia".
type PollMedia struct {
	Animation *Animation  `json:"animation,omitempty"`
	Audio     *Audio      `json:"audio,omitempty"`
	Document  *Document   `json:"document,omitempty"`
	Link      *Link       `json:"link,omitempty"`
	LivePhoto *LivePhoto  `json:"live_photo,omitempty"`
	Location  *Location   `json:"location,omitempty"`
	Photo     []PhotoSize `json:"photo,omitempty"`
	Sticker   *Sticker    `json:"sticker,omitempty"`
	Venue     *Venue      `json:"venue,omitempty"`
	Video     *Video      `json:"video,omitempty"`
}

// PollOption maps to Telegram Bot API type "PollOption".
type PollOption struct {
	PersistentID string          `json:"persistent_id"`
	Text         string          `json:"text"`
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	Media        *PollMedia      `json:"media,omitempty"`
	VoterCount   int64           `json:"voter_count"`
	AddedByUser  *User           `json:"added_by_user,omitempty"`
	AddedByChat  *Chat           `json:"added_by_chat,omitempty"`
	AdditionDate int64           `json:"addition_date,omitempty"`
}

// PollOptionAdded maps to Telegram Bot API type "PollOptionAdded".
type PollOptionAdded struct {
	PollMessage        MaybeInaccessibleMessage `json:"poll_message,omitempty"`
	OptionPersistentID string                   `json:"option_persistent_id"`
	OptionText         string                   `json:"option_text"`
	OptionTextEntities []MessageEntity          `json:"option_text_entities,omitempty"`
}

// PollOptionDeleted maps to Telegram Bot API type "PollOptionDeleted".
type PollOptionDeleted struct {
	PollMessage        MaybeInaccessibleMessage `json:"poll_message,omitempty"`
	OptionPersistentID string                   `json:"option_persistent_id"`
	OptionText         string                   `json:"option_text"`
	OptionTextEntities []MessageEntity          `json:"option_text_entities,omitempty"`
}

// PreCheckoutQuery maps to Telegram Bot API type "PreCheckoutQuery".
type PreCheckoutQuery struct {
	ID               string     `json:"id"`
	From             *User      `json:"from"`
	Currency         string     `json:"currency"`
	TotalAmount      int64      `json:"total_amount"`
	InvoicePayload   string     `json:"invoice_payload"`
	ShippingOptionID string     `json:"shipping_option_id,omitempty"`
	OrderInfo        *OrderInfo `json:"order_info,omitempty"`
}

// PreparedInlineMessage maps to Telegram Bot API type "PreparedInlineMessage".
type PreparedInlineMessage struct {
	ID             string `json:"id"`
	ExpirationDate int64  `json:"expiration_date"`
}

// PreparedKeyboardButton maps to Telegram Bot API type "PreparedKeyboardButton".
type PreparedKeyboardButton struct {
	ID string `json:"id"`
}

// ProximityAlertTriggered maps to Telegram Bot API type "ProximityAlertTriggered".
type ProximityAlertTriggered struct {
	Traveler *User `json:"traveler"`
	Watcher  *User `json:"watcher"`
	Distance int64 `json:"distance"`
}

// ReactionCount maps to Telegram Bot API type "ReactionCount".
type ReactionCount struct {
	Type       ReactionType `json:"type"`
	TotalCount int64        `json:"total_count"`
}

// ReactionType is a union type in Telegram Bot API.
type ReactionType interface {
	isReactionType()
}

// ReactionTypeCustomEmoji maps to Telegram Bot API type "ReactionTypeCustomEmoji".
type ReactionTypeCustomEmoji struct {
	Type          string `json:"type"`
	CustomEmojiID string `json:"custom_emoji_id"`
}

func (*ReactionTypeCustomEmoji) isReactionType() {}

// ReactionTypeEmoji maps to Telegram Bot API type "ReactionTypeEmoji".
type ReactionTypeEmoji struct {
	Type  string `json:"type"`
	Emoji string `json:"emoji"`
}

func (*ReactionTypeEmoji) isReactionType() {}

// ReactionTypePaid maps to Telegram Bot API type "ReactionTypePaid".
type ReactionTypePaid struct {
	Type string `json:"type"`
}

func (*ReactionTypePaid) isReactionType() {}

// RefundedPayment maps to Telegram Bot API type "RefundedPayment".
type RefundedPayment struct {
	Currency                string `json:"currency"`
	TotalAmount             int64  `json:"total_amount"`
	InvoicePayload          string `json:"invoice_payload"`
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	ProviderPaymentChargeID string `json:"provider_payment_charge_id,omitempty"`
}

// ReplyKeyboardMarkup maps to Telegram Bot API type "ReplyKeyboardMarkup".
type ReplyKeyboardMarkup struct {
	Keyboard              [][]KeyboardButton `json:"keyboard"`
	IsPersistent          bool               `json:"is_persistent,omitempty"`
	ResizeKeyboard        bool               `json:"resize_keyboard,omitempty"`
	OneTimeKeyboard       bool               `json:"one_time_keyboard,omitempty"`
	InputFieldPlaceholder string             `json:"input_field_placeholder,omitempty"`
	Selective             bool               `json:"selective,omitempty"`
	ForceReply            bool               `json:"force_reply,omitempty"`
}

// ReplyKeyboardRemove maps to Telegram Bot API type "ReplyKeyboardRemove".
type ReplyKeyboardRemove struct {
	RemoveKeyboard bool `json:"remove_keyboard"`
	Selective      bool `json:"selective,omitempty"`
}

// ReplyParameters maps to Telegram Bot API type "ReplyParameters".
type ReplyParameters struct {
	MessageID                int64           `json:"message_id,omitempty"`
	ChatID                   any             `json:"chat_id,omitempty"`
	EphemeralMessageID       int64           `json:"ephemeral_message_id,omitempty"`
	AllowSendingWithoutReply bool            `json:"allow_sending_without_reply,omitempty"`
	Quote                    string          `json:"quote,omitempty"`
	QuoteParseMode           string          `json:"quote_parse_mode,omitempty"`
	QuoteEntities            []MessageEntity `json:"quote_entities,omitempty"`
	QuotePosition            int64           `json:"quote_position,omitempty"`
	ChecklistTaskID          int64           `json:"checklist_task_id,omitempty"`
	PollOptionID             string          `json:"poll_option_id,omitempty"`
}

// RevenueWithdrawalState is a union type in Telegram Bot API.
type RevenueWithdrawalState interface {
	isRevenueWithdrawalState()
}

// RevenueWithdrawalStateFailed maps to Telegram Bot API type "RevenueWithdrawalStateFailed".
type RevenueWithdrawalStateFailed struct {
	Type string `json:"type"`
}

func (*RevenueWithdrawalStateFailed) isRevenueWithdrawalState() {}

// RevenueWithdrawalStatePending maps to Telegram Bot API type "RevenueWithdrawalStatePending".
type RevenueWithdrawalStatePending struct {
	Type string `json:"type"`
}

func (*RevenueWithdrawalStatePending) isRevenueWithdrawalState() {}

// RevenueWithdrawalStateSucceeded maps to Telegram Bot API type "RevenueWithdrawalStateSucceeded".
type RevenueWithdrawalStateSucceeded struct {
	Type string `json:"type"`
	Date int64  `json:"date"`
	URL  string `json:"url"`
}

func (*RevenueWithdrawalStateSucceeded) isRevenueWithdrawalState() {}

// RichBlock is a union type in Telegram Bot API.
type RichBlock interface {
	isRichBlock()
}

// RichBlockAnchor maps to Telegram Bot API type "RichBlockAnchor".
type RichBlockAnchor struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (*RichBlockAnchor) isRichBlock() {}

// RichBlockAnimation maps to Telegram Bot API type "RichBlockAnimation".
type RichBlockAnimation struct {
	Type       string            `json:"type"`
	Animation  *Animation        `json:"animation"`
	HasSpoiler bool              `json:"has_spoiler,omitempty"`
	Caption    *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockAnimation) isRichBlock() {}

// RichBlockAudio maps to Telegram Bot API type "RichBlockAudio".
type RichBlockAudio struct {
	Type    string            `json:"type"`
	Audio   *Audio            `json:"audio"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockAudio) isRichBlock() {}

// RichBlockBlockQuotation maps to Telegram Bot API type "RichBlockBlockQuotation".
type RichBlockBlockQuotation struct {
	Type   string      `json:"type"`
	Blocks []RichBlock `json:"blocks"`
	Credit RichText    `json:"credit,omitempty"`
}

func (*RichBlockBlockQuotation) isRichBlock() {}

// RichBlockButtons maps to Telegram Bot API type "RichBlockButtons".
type RichBlockButtons struct {
	Type    string              `json:"type"`
	Buttons []RichMessageButton `json:"buttons"`
	Align   string              `json:"align,omitempty"`
}

func (*RichBlockButtons) isRichBlock() {}

// RichBlockCaption maps to Telegram Bot API type "RichBlockCaption".
type RichBlockCaption struct {
	Text   RichText `json:"text"`
	Credit RichText `json:"credit,omitempty"`
}

// RichBlockCollage maps to Telegram Bot API type "RichBlockCollage".
type RichBlockCollage struct {
	Type    string            `json:"type"`
	Blocks  []RichBlock       `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockCollage) isRichBlock() {}

// RichBlockDetails maps to Telegram Bot API type "RichBlockDetails".
type RichBlockDetails struct {
	Type    string      `json:"type"`
	Summary RichText    `json:"summary"`
	Blocks  []RichBlock `json:"blocks"`
	IsOpen  bool        `json:"is_open,omitempty"`
}

func (*RichBlockDetails) isRichBlock() {}

// RichBlockDivider maps to Telegram Bot API type "RichBlockDivider".
type RichBlockDivider struct {
	Type string `json:"type"`
}

func (*RichBlockDivider) isRichBlock() {}

// RichBlockDocument maps to Telegram Bot API type "RichBlockDocument".
type RichBlockDocument struct {
	Type     string            `json:"type"`
	Document *Document         `json:"document"`
	Caption  *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockDocument) isRichBlock() {}

// RichBlockExpandableBlockQuotation maps to Telegram Bot API type "RichBlockExpandableBlockQuotation".
type RichBlockExpandableBlockQuotation struct {
	Type   string   `json:"type"`
	Text   RichText `json:"text"`
	Credit RichText `json:"credit,omitempty"`
}

func (*RichBlockExpandableBlockQuotation) isRichBlock() {}

// RichBlockFooter maps to Telegram Bot API type "RichBlockFooter".
type RichBlockFooter struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichBlockFooter) isRichBlock() {}

// RichBlockList maps to Telegram Bot API type "RichBlockList".
type RichBlockList struct {
	Type  string              `json:"type"`
	Items []RichBlockListItem `json:"items"`
}

func (*RichBlockList) isRichBlock() {}

// RichBlockListItem maps to Telegram Bot API type "RichBlockListItem".
type RichBlockListItem struct {
	Label       string      `json:"label"`
	Blocks      []RichBlock `json:"blocks"`
	HasCheckbox bool        `json:"has_checkbox,omitempty"`
	IsChecked   bool        `json:"is_checked,omitempty"`
	Value       int64       `json:"value,omitempty"`
	Type        string      `json:"type,omitempty"`
}

// RichBlockMap maps to Telegram Bot API type "RichBlockMap".
type RichBlockMap struct {
	Type     string            `json:"type"`
	Location *Location         `json:"location"`
	Zoom     int64             `json:"zoom"`
	Width    int64             `json:"width"`
	Height   int64             `json:"height"`
	Caption  *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockMap) isRichBlock() {}

// RichBlockMathematicalExpression maps to Telegram Bot API type "RichBlockMathematicalExpression".
type RichBlockMathematicalExpression struct {
	Type       string `json:"type"`
	Expression string `json:"expression"`
}

func (*RichBlockMathematicalExpression) isRichBlock() {}

// RichBlockParagraph maps to Telegram Bot API type "RichBlockParagraph".
type RichBlockParagraph struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichBlockParagraph) isRichBlock() {}

// RichBlockPhoto maps to Telegram Bot API type "RichBlockPhoto".
type RichBlockPhoto struct {
	Type       string            `json:"type"`
	Photo      []PhotoSize       `json:"photo"`
	HasSpoiler bool              `json:"has_spoiler,omitempty"`
	Caption    *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockPhoto) isRichBlock() {}

// RichBlockPreformatted maps to Telegram Bot API type "RichBlockPreformatted".
type RichBlockPreformatted struct {
	Type     string   `json:"type"`
	Text     RichText `json:"text"`
	Language string   `json:"language,omitempty"`
}

func (*RichBlockPreformatted) isRichBlock() {}

// RichBlockPullQuotation maps to Telegram Bot API type "RichBlockPullQuotation".
type RichBlockPullQuotation struct {
	Type   string   `json:"type"`
	Text   RichText `json:"text"`
	Credit RichText `json:"credit,omitempty"`
}

func (*RichBlockPullQuotation) isRichBlock() {}

// RichBlockSectionHeading maps to Telegram Bot API type "RichBlockSectionHeading".
type RichBlockSectionHeading struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
	Size int64    `json:"size"`
}

func (*RichBlockSectionHeading) isRichBlock() {}

// RichBlockSlideshow maps to Telegram Bot API type "RichBlockSlideshow".
type RichBlockSlideshow struct {
	Type    string            `json:"type"`
	Blocks  []RichBlock       `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockSlideshow) isRichBlock() {}

// RichBlockTable maps to Telegram Bot API type "RichBlockTable".
type RichBlockTable struct {
	Type       string                 `json:"type"`
	Cells      [][]RichBlockTableCell `json:"cells"`
	IsBordered bool                   `json:"is_bordered,omitempty"`
	IsStriped  bool                   `json:"is_striped,omitempty"`
	IsCompact  bool                   `json:"is_compact,omitempty"`
	Caption    RichText               `json:"caption,omitempty"`
}

func (*RichBlockTable) isRichBlock() {}

// RichBlockTableCell maps to Telegram Bot API type "RichBlockTableCell".
type RichBlockTableCell struct {
	Text     RichText `json:"text,omitempty"`
	IsHeader bool     `json:"is_header,omitempty"`
	Colspan  int64    `json:"colspan,omitempty"`
	Rowspan  int64    `json:"rowspan,omitempty"`
	Align    string   `json:"align"`
	Valign   string   `json:"valign"`
}

// RichBlockThinking maps to Telegram Bot API type "RichBlockThinking".
type RichBlockThinking struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichBlockThinking) isRichBlock() {}

// RichBlockVideo maps to Telegram Bot API type "RichBlockVideo".
type RichBlockVideo struct {
	Type       string            `json:"type"`
	Video      *Video            `json:"video"`
	HasSpoiler bool              `json:"has_spoiler,omitempty"`
	Caption    *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockVideo) isRichBlock() {}

// RichBlockVoiceNote maps to Telegram Bot API type "RichBlockVoiceNote".
type RichBlockVoiceNote struct {
	Type      string            `json:"type"`
	VoiceNote *Voice            `json:"voice_note"`
	Caption   *RichBlockCaption `json:"caption,omitempty"`
}

func (*RichBlockVoiceNote) isRichBlock() {}

// RichMessage maps to Telegram Bot API type "RichMessage".
type RichMessage struct {
	Blocks []RichBlock `json:"blocks"`
	IsRtl  bool        `json:"is_rtl,omitempty"`
}

// RichMessageButton maps to Telegram Bot API type "RichMessageButton".
type RichMessageButton struct {
	Text                         RichText                     `json:"text"`
	Style                        string                       `json:"style,omitempty"`
	URL                          string                       `json:"url,omitempty"`
	CallbackData                 string                       `json:"callback_data,omitempty"`
	WebApp                       *WebAppInfo                  `json:"web_app,omitempty"`
	LoginURL                     *LoginUrl                    `json:"login_url,omitempty"`
	SwitchInlineQuery            string                       `json:"switch_inline_query,omitempty"`
	SwitchInlineQueryCurrentChat string                       `json:"switch_inline_query_current_chat,omitempty"`
	SwitchInlineQueryChosenChat  *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	CopyText                     *CopyTextButton              `json:"copy_text,omitempty"`
	Disabled                     *DisabledButton              `json:"disabled,omitempty"`
}

// RichText is a union type in Telegram Bot API.
type RichText interface {
	isRichText()
}

// RichTextString represents the plain string form of RichText.
type RichTextString string

func (RichTextString) isRichText() {}

// RichTextArray represents the recursive array form of RichText.
type RichTextArray []RichText

func (RichTextArray) isRichText() {}

// RichTextAnchor maps to Telegram Bot API type "RichTextAnchor".
type RichTextAnchor struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (*RichTextAnchor) isRichText() {}

// RichTextAnchorLink maps to Telegram Bot API type "RichTextAnchorLink".
type RichTextAnchorLink struct {
	Type       string   `json:"type"`
	Text       RichText `json:"text"`
	AnchorName string   `json:"anchor_name"`
}

func (*RichTextAnchorLink) isRichText() {}

// RichTextBankCardNumber maps to Telegram Bot API type "RichTextBankCardNumber".
type RichTextBankCardNumber struct {
	Type           string   `json:"type"`
	Text           RichText `json:"text"`
	BankCardNumber string   `json:"bank_card_number"`
}

func (*RichTextBankCardNumber) isRichText() {}

// RichTextBold maps to Telegram Bot API type "RichTextBold".
type RichTextBold struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextBold) isRichText() {}

// RichTextBotCommand maps to Telegram Bot API type "RichTextBotCommand".
type RichTextBotCommand struct {
	Type       string   `json:"type"`
	Text       RichText `json:"text"`
	BotCommand string   `json:"bot_command"`
}

func (*RichTextBotCommand) isRichText() {}

// RichTextButton maps to Telegram Bot API type "RichTextButton".
type RichTextButton struct {
	Type   string             `json:"type"`
	Button *RichMessageButton `json:"button"`
}

func (*RichTextButton) isRichText() {}

// RichTextCashtag maps to Telegram Bot API type "RichTextCashtag".
type RichTextCashtag struct {
	Type    string   `json:"type"`
	Text    RichText `json:"text"`
	Cashtag string   `json:"cashtag"`
}

func (*RichTextCashtag) isRichText() {}

// RichTextCode maps to Telegram Bot API type "RichTextCode".
type RichTextCode struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextCode) isRichText() {}

// RichTextCustomEmoji maps to Telegram Bot API type "RichTextCustomEmoji".
type RichTextCustomEmoji struct {
	Type            string `json:"type"`
	CustomEmojiID   string `json:"custom_emoji_id"`
	AlternativeText string `json:"alternative_text"`
}

func (*RichTextCustomEmoji) isRichText() {}

// RichTextDateTime maps to Telegram Bot API type "RichTextDateTime".
type RichTextDateTime struct {
	Type           string   `json:"type"`
	Text           RichText `json:"text"`
	UnixTime       int64    `json:"unix_time"`
	DateTimeFormat string   `json:"date_time_format"`
}

func (*RichTextDateTime) isRichText() {}

// RichTextEmailAddress maps to Telegram Bot API type "RichTextEmailAddress".
type RichTextEmailAddress struct {
	Type         string   `json:"type"`
	Text         RichText `json:"text"`
	EmailAddress string   `json:"email_address"`
}

func (*RichTextEmailAddress) isRichText() {}

// RichTextHashtag maps to Telegram Bot API type "RichTextHashtag".
type RichTextHashtag struct {
	Type    string   `json:"type"`
	Text    RichText `json:"text"`
	Hashtag string   `json:"hashtag"`
}

func (*RichTextHashtag) isRichText() {}

// RichTextItalic maps to Telegram Bot API type "RichTextItalic".
type RichTextItalic struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextItalic) isRichText() {}

// RichTextMarked maps to Telegram Bot API type "RichTextMarked".
type RichTextMarked struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextMarked) isRichText() {}

// RichTextMathematicalExpression maps to Telegram Bot API type "RichTextMathematicalExpression".
type RichTextMathematicalExpression struct {
	Type       string `json:"type"`
	Expression string `json:"expression"`
}

func (*RichTextMathematicalExpression) isRichText() {}

// RichTextMention maps to Telegram Bot API type "RichTextMention".
type RichTextMention struct {
	Type     string   `json:"type"`
	Text     RichText `json:"text"`
	Username string   `json:"username"`
}

func (*RichTextMention) isRichText() {}

// RichTextPhoneNumber maps to Telegram Bot API type "RichTextPhoneNumber".
type RichTextPhoneNumber struct {
	Type        string   `json:"type"`
	Text        RichText `json:"text"`
	PhoneNumber string   `json:"phone_number"`
}

func (*RichTextPhoneNumber) isRichText() {}

// RichTextReference maps to Telegram Bot API type "RichTextReference".
type RichTextReference struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
	Name string   `json:"name"`
}

func (*RichTextReference) isRichText() {}

// RichTextReferenceLink maps to Telegram Bot API type "RichTextReferenceLink".
type RichTextReferenceLink struct {
	Type          string   `json:"type"`
	Text          RichText `json:"text"`
	ReferenceName string   `json:"reference_name"`
}

func (*RichTextReferenceLink) isRichText() {}

// RichTextSpoiler maps to Telegram Bot API type "RichTextSpoiler".
type RichTextSpoiler struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextSpoiler) isRichText() {}

// RichTextStrikethrough maps to Telegram Bot API type "RichTextStrikethrough".
type RichTextStrikethrough struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextStrikethrough) isRichText() {}

// RichTextSubscript maps to Telegram Bot API type "RichTextSubscript".
type RichTextSubscript struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextSubscript) isRichText() {}

// RichTextSuperscript maps to Telegram Bot API type "RichTextSuperscript".
type RichTextSuperscript struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextSuperscript) isRichText() {}

// RichTextTextMention maps to Telegram Bot API type "RichTextTextMention".
type RichTextTextMention struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
	User *User    `json:"user"`
}

func (*RichTextTextMention) isRichText() {}

// RichTextUnderline maps to Telegram Bot API type "RichTextUnderline".
type RichTextUnderline struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

func (*RichTextUnderline) isRichText() {}

// RichTextUrl maps to Telegram Bot API type "RichTextUrl".
type RichTextUrl struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
	URL  string   `json:"url"`
}

func (*RichTextUrl) isRichText() {}

// SentGuestMessage maps to Telegram Bot API type "SentGuestMessage".
type SentGuestMessage struct {
	InlineMessageID string `json:"inline_message_id"`
}

// SentWebAppMessage maps to Telegram Bot API type "SentWebAppMessage".
type SentWebAppMessage struct {
	InlineMessageID string `json:"inline_message_id,omitempty"`
}

// SharedUser maps to Telegram Bot API type "SharedUser".
type SharedUser struct {
	UserID    int64       `json:"user_id"`
	FirstName string      `json:"first_name,omitempty"`
	LastName  string      `json:"last_name,omitempty"`
	Username  string      `json:"username,omitempty"`
	Photo     []PhotoSize `json:"photo,omitempty"`
}

// ShippingAddress maps to Telegram Bot API type "ShippingAddress".
type ShippingAddress struct {
	CountryCode string `json:"country_code"`
	State       string `json:"state"`
	City        string `json:"city"`
	StreetLine1 string `json:"street_line1"`
	StreetLine2 string `json:"street_line2"`
	PostCode    string `json:"post_code"`
}

// ShippingOption maps to Telegram Bot API type "ShippingOption".
type ShippingOption struct {
	ID     string         `json:"id"`
	Title  string         `json:"title"`
	Prices []LabeledPrice `json:"prices"`
}

// ShippingQuery maps to Telegram Bot API type "ShippingQuery".
type ShippingQuery struct {
	ID              string           `json:"id"`
	From            *User            `json:"from"`
	InvoicePayload  string           `json:"invoice_payload"`
	ShippingAddress *ShippingAddress `json:"shipping_address"`
}

// StarAmount maps to Telegram Bot API type "StarAmount".
type StarAmount struct {
	Amount         int64 `json:"amount"`
	NanostarAmount int64 `json:"nanostar_amount,omitempty"`
}

// StarTransaction maps to Telegram Bot API type "StarTransaction".
type StarTransaction struct {
	ID             string             `json:"id"`
	Amount         int64              `json:"amount"`
	NanostarAmount int64              `json:"nanostar_amount,omitempty"`
	Date           int64              `json:"date"`
	Source         TransactionPartner `json:"source,omitempty"`
	Receiver       TransactionPartner `json:"receiver,omitempty"`
}

// StarTransactions maps to Telegram Bot API type "StarTransactions".
type StarTransactions struct {
	Transactions []StarTransaction `json:"transactions"`
}

// Sticker maps to Telegram Bot API type "Sticker".
type Sticker struct {
	FileID           string        `json:"file_id"`
	FileUniqueID     string        `json:"file_unique_id"`
	Type             string        `json:"type"`
	Width            int64         `json:"width"`
	Height           int64         `json:"height"`
	IsAnimated       bool          `json:"is_animated"`
	IsVideo          bool          `json:"is_video"`
	Thumbnail        *PhotoSize    `json:"thumbnail,omitempty"`
	Emoji            string        `json:"emoji,omitempty"`
	SetName          string        `json:"set_name,omitempty"`
	PremiumAnimation *File         `json:"premium_animation,omitempty"`
	MaskPosition     *MaskPosition `json:"mask_position,omitempty"`
	CustomEmojiID    string        `json:"custom_emoji_id,omitempty"`
	NeedsRepainting  bool          `json:"needs_repainting,omitempty"`
	FileSize         int64         `json:"file_size,omitempty"`
}

// StickerSet maps to Telegram Bot API type "StickerSet".
type StickerSet struct {
	Name        string     `json:"name"`
	Title       string     `json:"title"`
	StickerType string     `json:"sticker_type"`
	Stickers    []Sticker  `json:"stickers"`
	Thumbnail   *PhotoSize `json:"thumbnail,omitempty"`
}

// Story maps to Telegram Bot API type "Story".
type Story struct {
	Chat *Chat `json:"chat"`
	ID   int64 `json:"id"`
}

// StoryArea maps to Telegram Bot API type "StoryArea".
type StoryArea struct {
	Position *StoryAreaPosition `json:"position"`
	Type     StoryAreaType      `json:"type"`
}

// StoryAreaPosition maps to Telegram Bot API type "StoryAreaPosition".
type StoryAreaPosition struct {
	XPercentage            float64 `json:"x_percentage"`
	YPercentage            float64 `json:"y_percentage"`
	WidthPercentage        float64 `json:"width_percentage"`
	HeightPercentage       float64 `json:"height_percentage"`
	RotationAngle          float64 `json:"rotation_angle"`
	CornerRadiusPercentage float64 `json:"corner_radius_percentage"`
}

// StoryAreaType is a union type in Telegram Bot API.
type StoryAreaType interface {
	isStoryAreaType()
}

// StoryAreaTypeLink maps to Telegram Bot API type "StoryAreaTypeLink".
type StoryAreaTypeLink struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

func (*StoryAreaTypeLink) isStoryAreaType() {}

// StoryAreaTypeLocation maps to Telegram Bot API type "StoryAreaTypeLocation".
type StoryAreaTypeLocation struct {
	Type      string           `json:"type"`
	Latitude  float64          `json:"latitude"`
	Longitude float64          `json:"longitude"`
	Address   *LocationAddress `json:"address,omitempty"`
}

func (*StoryAreaTypeLocation) isStoryAreaType() {}

// StoryAreaTypeSuggestedReaction maps to Telegram Bot API type "StoryAreaTypeSuggestedReaction".
type StoryAreaTypeSuggestedReaction struct {
	Type         string       `json:"type"`
	ReactionType ReactionType `json:"reaction_type"`
	IsDark       bool         `json:"is_dark,omitempty"`
	IsFlipped    bool         `json:"is_flipped,omitempty"`
}

func (*StoryAreaTypeSuggestedReaction) isStoryAreaType() {}

// StoryAreaTypeUniqueGift maps to Telegram Bot API type "StoryAreaTypeUniqueGift".
type StoryAreaTypeUniqueGift struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (*StoryAreaTypeUniqueGift) isStoryAreaType() {}

// StoryAreaTypeWeather maps to Telegram Bot API type "StoryAreaTypeWeather".
type StoryAreaTypeWeather struct {
	Type            string  `json:"type"`
	Temperature     float64 `json:"temperature"`
	Emoji           string  `json:"emoji"`
	BackgroundColor int64   `json:"background_color"`
}

func (*StoryAreaTypeWeather) isStoryAreaType() {}

// SuccessfulPayment maps to Telegram Bot API type "SuccessfulPayment".
type SuccessfulPayment struct {
	Currency                   string     `json:"currency"`
	TotalAmount                int64      `json:"total_amount"`
	InvoicePayload             string     `json:"invoice_payload"`
	SubscriptionExpirationDate int64      `json:"subscription_expiration_date,omitempty"`
	IsRecurring                bool       `json:"is_recurring,omitempty"`
	IsFirstRecurring           bool       `json:"is_first_recurring,omitempty"`
	ShippingOptionID           string     `json:"shipping_option_id,omitempty"`
	OrderInfo                  *OrderInfo `json:"order_info,omitempty"`
	TelegramPaymentChargeID    string     `json:"telegram_payment_charge_id"`
	ProviderPaymentChargeID    string     `json:"provider_payment_charge_id"`
}

// SuggestedPostApprovalFailed maps to Telegram Bot API type "SuggestedPostApprovalFailed".
type SuggestedPostApprovalFailed struct {
	SuggestedPostMessage *Message            `json:"suggested_post_message,omitempty"`
	Price                *SuggestedPostPrice `json:"price"`
}

// SuggestedPostApproved maps to Telegram Bot API type "SuggestedPostApproved".
type SuggestedPostApproved struct {
	SuggestedPostMessage *Message            `json:"suggested_post_message,omitempty"`
	Price                *SuggestedPostPrice `json:"price,omitempty"`
	SendDate             int64               `json:"send_date"`
}

// SuggestedPostDeclined maps to Telegram Bot API type "SuggestedPostDeclined".
type SuggestedPostDeclined struct {
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	Comment              string   `json:"comment,omitempty"`
}

// SuggestedPostInfo maps to Telegram Bot API type "SuggestedPostInfo".
type SuggestedPostInfo struct {
	State    string              `json:"state"`
	Price    *SuggestedPostPrice `json:"price,omitempty"`
	SendDate int64               `json:"send_date,omitempty"`
}

// SuggestedPostPaid maps to Telegram Bot API type "SuggestedPostPaid".
type SuggestedPostPaid struct {
	SuggestedPostMessage *Message    `json:"suggested_post_message,omitempty"`
	Currency             string      `json:"currency"`
	Amount               int64       `json:"amount,omitempty"`
	StarAmount           *StarAmount `json:"star_amount,omitempty"`
}

// SuggestedPostParameters maps to Telegram Bot API type "SuggestedPostParameters".
type SuggestedPostParameters struct {
	Price    *SuggestedPostPrice `json:"price,omitempty"`
	SendDate int64               `json:"send_date,omitempty"`
}

// SuggestedPostPrice maps to Telegram Bot API type "SuggestedPostPrice".
type SuggestedPostPrice struct {
	Currency string `json:"currency"`
	Amount   int64  `json:"amount"`
}

// SuggestedPostRefunded maps to Telegram Bot API type "SuggestedPostRefunded".
type SuggestedPostRefunded struct {
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	Reason               string   `json:"reason"`
}

// SwitchInlineQueryChosenChat maps to Telegram Bot API type "SwitchInlineQueryChosenChat".
type SwitchInlineQueryChosenChat struct {
	Query             string `json:"query,omitempty"`
	AllowUserChats    bool   `json:"allow_user_chats,omitempty"`
	AllowBotChats     bool   `json:"allow_bot_chats,omitempty"`
	AllowGroupChats   bool   `json:"allow_group_chats,omitempty"`
	AllowChannelChats bool   `json:"allow_channel_chats,omitempty"`
}

// TextQuote maps to Telegram Bot API type "TextQuote".
type TextQuote struct {
	Text     string          `json:"text"`
	Entities []MessageEntity `json:"entities,omitempty"`
	Position int64           `json:"position"`
	IsManual bool            `json:"is_manual,omitempty"`
}

// TransactionPartner is a union type in Telegram Bot API.
type TransactionPartner interface {
	isTransactionPartner()
}

// TransactionPartnerAffiliateProgram maps to Telegram Bot API type "TransactionPartnerAffiliateProgram".
type TransactionPartnerAffiliateProgram struct {
	Type               string `json:"type"`
	SponsorUser        *User  `json:"sponsor_user,omitempty"`
	CommissionPerMille int64  `json:"commission_per_mille"`
}

func (*TransactionPartnerAffiliateProgram) isTransactionPartner() {}

// TransactionPartnerChat maps to Telegram Bot API type "TransactionPartnerChat".
type TransactionPartnerChat struct {
	Type string `json:"type"`
	Chat *Chat  `json:"chat"`
	Gift *Gift  `json:"gift,omitempty"`
}

func (*TransactionPartnerChat) isTransactionPartner() {}

// TransactionPartnerFragment maps to Telegram Bot API type "TransactionPartnerFragment".
type TransactionPartnerFragment struct {
	Type            string                 `json:"type"`
	WithdrawalState RevenueWithdrawalState `json:"withdrawal_state,omitempty"`
}

func (*TransactionPartnerFragment) isTransactionPartner() {}

// TransactionPartnerOther maps to Telegram Bot API type "TransactionPartnerOther".
type TransactionPartnerOther struct {
	Type string `json:"type"`
}

func (*TransactionPartnerOther) isTransactionPartner() {}

// TransactionPartnerTelegramAds maps to Telegram Bot API type "TransactionPartnerTelegramAds".
type TransactionPartnerTelegramAds struct {
	Type string `json:"type"`
}

func (*TransactionPartnerTelegramAds) isTransactionPartner() {}

// TransactionPartnerTelegramApi maps to Telegram Bot API type "TransactionPartnerTelegramApi".
type TransactionPartnerTelegramApi struct {
	Type         string `json:"type"`
	RequestCount int64  `json:"request_count"`
}

func (*TransactionPartnerTelegramApi) isTransactionPartner() {}

// TransactionPartnerUser maps to Telegram Bot API type "TransactionPartnerUser".
type TransactionPartnerUser struct {
	Type                        string         `json:"type"`
	TransactionType             string         `json:"transaction_type"`
	User                        *User          `json:"user"`
	Affiliate                   *AffiliateInfo `json:"affiliate,omitempty"`
	InvoicePayload              string         `json:"invoice_payload,omitempty"`
	SubscriptionPeriod          int64          `json:"subscription_period,omitempty"`
	PaidMedia                   []PaidMedia    `json:"paid_media,omitempty"`
	PaidMediaPayload            string         `json:"paid_media_payload,omitempty"`
	Gift                        *Gift          `json:"gift,omitempty"`
	PremiumSubscriptionDuration int64          `json:"premium_subscription_duration,omitempty"`
}

func (*TransactionPartnerUser) isTransactionPartner() {}

// UniqueGift maps to Telegram Bot API type "UniqueGift".
type UniqueGift struct {
	GiftID           string              `json:"gift_id"`
	BaseName         string              `json:"base_name"`
	Name             string              `json:"name"`
	Number           int64               `json:"number"`
	Model            *UniqueGiftModel    `json:"model"`
	Symbol           *UniqueGiftSymbol   `json:"symbol"`
	Backdrop         *UniqueGiftBackdrop `json:"backdrop"`
	IsPremium        bool                `json:"is_premium,omitempty"`
	IsBurned         bool                `json:"is_burned,omitempty"`
	IsFromBlockchain bool                `json:"is_from_blockchain,omitempty"`
	Colors           *UniqueGiftColors   `json:"colors,omitempty"`
	PublisherChat    *Chat               `json:"publisher_chat,omitempty"`
}

// UniqueGiftBackdrop maps to Telegram Bot API type "UniqueGiftBackdrop".
type UniqueGiftBackdrop struct {
	Name           string                    `json:"name"`
	Colors         *UniqueGiftBackdropColors `json:"colors"`
	RarityPerMille int64                     `json:"rarity_per_mille"`
}

// UniqueGiftBackdropColors maps to Telegram Bot API type "UniqueGiftBackdropColors".
type UniqueGiftBackdropColors struct {
	CenterColor int64 `json:"center_color"`
	EdgeColor   int64 `json:"edge_color"`
	SymbolColor int64 `json:"symbol_color"`
	TextColor   int64 `json:"text_color"`
}

// UniqueGiftColors maps to Telegram Bot API type "UniqueGiftColors".
type UniqueGiftColors struct {
	ModelCustomEmojiID    string  `json:"model_custom_emoji_id"`
	SymbolCustomEmojiID   string  `json:"symbol_custom_emoji_id"`
	LightThemeMainColor   int64   `json:"light_theme_main_color"`
	LightThemeOtherColors []int64 `json:"light_theme_other_colors"`
	DarkThemeMainColor    int64   `json:"dark_theme_main_color"`
	DarkThemeOtherColors  []int64 `json:"dark_theme_other_colors"`
}

// UniqueGiftInfo maps to Telegram Bot API type "UniqueGiftInfo".
type UniqueGiftInfo struct {
	Gift               *UniqueGift     `json:"gift"`
	Origin             string          `json:"origin"`
	Text               string          `json:"text,omitempty"`
	Entities           []MessageEntity `json:"entities,omitempty"`
	IsPrivate          bool            `json:"is_private,omitempty"`
	LastResaleCurrency string          `json:"last_resale_currency,omitempty"`
	LastResaleAmount   int64           `json:"last_resale_amount,omitempty"`
	OwnedGiftID        string          `json:"owned_gift_id,omitempty"`
	TransferStarCount  int64           `json:"transfer_star_count,omitempty"`
	NextTransferDate   int64           `json:"next_transfer_date,omitempty"`
}

// UniqueGiftModel maps to Telegram Bot API type "UniqueGiftModel".
type UniqueGiftModel struct {
	Name           string   `json:"name"`
	Sticker        *Sticker `json:"sticker"`
	RarityPerMille int64    `json:"rarity_per_mille"`
	Rarity         string   `json:"rarity,omitempty"`
}

// UniqueGiftSymbol maps to Telegram Bot API type "UniqueGiftSymbol".
type UniqueGiftSymbol struct {
	Name           string   `json:"name"`
	Sticker        *Sticker `json:"sticker"`
	RarityPerMille int64    `json:"rarity_per_mille"`
}

// Update maps to Telegram Bot API type "Update".
type Update struct {
	UpdateID                 int64                        `json:"update_id"`
	Message                  *Message                     `json:"message,omitempty"`
	EditedMessage            *Message                     `json:"edited_message,omitempty"`
	ChannelPost              *Message                     `json:"channel_post,omitempty"`
	EditedChannelPost        *Message                     `json:"edited_channel_post,omitempty"`
	BusinessConnection       *BusinessConnection          `json:"business_connection,omitempty"`
	BusinessMessage          *Message                     `json:"business_message,omitempty"`
	EditedBusinessMessage    *Message                     `json:"edited_business_message,omitempty"`
	DeletedBusinessMessages  *BusinessMessagesDeleted     `json:"deleted_business_messages,omitempty"`
	GuestMessage             *Message                     `json:"guest_message,omitempty"`
	MessageReaction          *MessageReactionUpdated      `json:"message_reaction,omitempty"`
	MessageReactionCount     *MessageReactionCountUpdated `json:"message_reaction_count,omitempty"`
	InlineQuery              *InlineQuery                 `json:"inline_query,omitempty"`
	ChosenInlineResult       *ChosenInlineResult          `json:"chosen_inline_result,omitempty"`
	CallbackQuery            *CallbackQuery               `json:"callback_query,omitempty"`
	ShippingQuery            *ShippingQuery               `json:"shipping_query,omitempty"`
	PreCheckoutQuery         *PreCheckoutQuery            `json:"pre_checkout_query,omitempty"`
	PurchasedPaidMedia       *PaidMediaPurchased          `json:"purchased_paid_media,omitempty"`
	Poll                     *Poll                        `json:"poll,omitempty"`
	PollAnswer               *PollAnswer                  `json:"poll_answer,omitempty"`
	MyChatMember             *ChatMemberUpdated           `json:"my_chat_member,omitempty"`
	ChatMember               *ChatMemberUpdated           `json:"chat_member,omitempty"`
	ChatJoinRequest          *ChatJoinRequest             `json:"chat_join_request,omitempty"`
	ChatBoost                *ChatBoostUpdated            `json:"chat_boost,omitempty"`
	RemovedChatBoost         *ChatBoostRemoved            `json:"removed_chat_boost,omitempty"`
	ManagedBot               *ManagedBotUpdated           `json:"managed_bot,omitempty"`
	Subscription             *BotSubscriptionUpdated      `json:"subscription,omitempty"`
	StoppedMessageGeneration *MessageGenerationStopped    `json:"stopped_message_generation,omitempty"`
}

// User maps to Telegram Bot API type "User".
type User struct {
	ID                         int64  `json:"id"`
	IsBot                      bool   `json:"is_bot"`
	FirstName                  string `json:"first_name"`
	LastName                   string `json:"last_name,omitempty"`
	Username                   string `json:"username,omitempty"`
	LanguageCode               string `json:"language_code,omitempty"`
	IsPremium                  bool   `json:"is_premium,omitempty"`
	AddedToAttachmentMenu      bool   `json:"added_to_attachment_menu,omitempty"`
	CanJoinGroups              bool   `json:"can_join_groups,omitempty"`
	CanReadAllGroupMessages    bool   `json:"can_read_all_group_messages,omitempty"`
	SupportsGuestQueries       bool   `json:"supports_guest_queries,omitempty"`
	SupportsInlineQueries      bool   `json:"supports_inline_queries,omitempty"`
	CanConnectToBusiness       bool   `json:"can_connect_to_business,omitempty"`
	HasMainWebApp              bool   `json:"has_main_web_app,omitempty"`
	HasTopicsEnabled           bool   `json:"has_topics_enabled,omitempty"`
	AllowsUsersToCreateTopics  bool   `json:"allows_users_to_create_topics,omitempty"`
	CanManageBots              bool   `json:"can_manage_bots,omitempty"`
	SupportsJoinRequestQueries bool   `json:"supports_join_request_queries,omitempty"`
}

// UserChatBoosts maps to Telegram Bot API type "UserChatBoosts".
type UserChatBoosts struct {
	Boosts []ChatBoost `json:"boosts"`
}

// UserProfileAudios maps to Telegram Bot API type "UserProfileAudios".
type UserProfileAudios struct {
	TotalCount int64   `json:"total_count"`
	Audios     []Audio `json:"audios"`
}

// UserProfilePhotos maps to Telegram Bot API type "UserProfilePhotos".
type UserProfilePhotos struct {
	TotalCount int64         `json:"total_count"`
	Photos     [][]PhotoSize `json:"photos"`
}

// UserRating maps to Telegram Bot API type "UserRating".
type UserRating struct {
	Level              int64 `json:"level"`
	Rating             int64 `json:"rating"`
	CurrentLevelRating int64 `json:"current_level_rating"`
	NextLevelRating    int64 `json:"next_level_rating,omitempty"`
}

// UsersShared maps to Telegram Bot API type "UsersShared".
type UsersShared struct {
	RequestID int64        `json:"request_id"`
	Users     []SharedUser `json:"users"`
}

// Venue maps to Telegram Bot API type "Venue".
type Venue struct {
	Location        *Location `json:"location"`
	Title           string    `json:"title"`
	Address         string    `json:"address"`
	FoursquareID    string    `json:"foursquare_id,omitempty"`
	FoursquareType  string    `json:"foursquare_type,omitempty"`
	GooglePlaceID   string    `json:"google_place_id,omitempty"`
	GooglePlaceType string    `json:"google_place_type,omitempty"`
}

// Video maps to Telegram Bot API type "Video".
type Video struct {
	FileID         string         `json:"file_id"`
	FileUniqueID   string         `json:"file_unique_id"`
	Width          int64          `json:"width"`
	Height         int64          `json:"height"`
	Duration       int64          `json:"duration"`
	Thumbnail      *PhotoSize     `json:"thumbnail,omitempty"`
	Cover          []PhotoSize    `json:"cover,omitempty"`
	StartTimestamp int64          `json:"start_timestamp,omitempty"`
	Qualities      []VideoQuality `json:"qualities,omitempty"`
	FileName       string         `json:"file_name,omitempty"`
	MimeType       string         `json:"mime_type,omitempty"`
	FileSize       int64          `json:"file_size,omitempty"`
}

// VideoChatEnded maps to Telegram Bot API type "VideoChatEnded".
type VideoChatEnded struct {
	Duration int64 `json:"duration"`
}

// VideoChatParticipantsInvited maps to Telegram Bot API type "VideoChatParticipantsInvited".
type VideoChatParticipantsInvited struct {
	Users []User `json:"users"`
}

// VideoChatScheduled maps to Telegram Bot API type "VideoChatScheduled".
type VideoChatScheduled struct {
	StartDate int64 `json:"start_date"`
}

// VideoChatStarted maps to Telegram Bot API type "VideoChatStarted".
type VideoChatStarted struct {
}

// VideoNote maps to Telegram Bot API type "VideoNote".
type VideoNote struct {
	FileID       string     `json:"file_id"`
	FileUniqueID string     `json:"file_unique_id"`
	Length       int64      `json:"length"`
	Duration     int64      `json:"duration"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
	FileSize     int64      `json:"file_size,omitempty"`
}

// VideoQuality maps to Telegram Bot API type "VideoQuality".
type VideoQuality struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	Width        int64  `json:"width"`
	Height       int64  `json:"height"`
	Codec        string `json:"codec"`
	FileSize     int64  `json:"file_size,omitempty"`
}

// Voice maps to Telegram Bot API type "Voice".
type Voice struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	Duration     int64  `json:"duration"`
	MimeType     string `json:"mime_type,omitempty"`
	FileSize     int64  `json:"file_size,omitempty"`
}

// WebAppData maps to Telegram Bot API type "WebAppData".
type WebAppData struct {
	Data       string `json:"data"`
	ButtonText string `json:"button_text"`
}

// WebAppInfo maps to Telegram Bot API type "WebAppInfo".
type WebAppInfo struct {
	URL string `json:"url"`
}

// WebhookInfo maps to Telegram Bot API type "WebhookInfo".
type WebhookInfo struct {
	URL                          string   `json:"url"`
	HasCustomCertificate         bool     `json:"has_custom_certificate"`
	PendingUpdateCount           int64    `json:"pending_update_count"`
	IPAddress                    string   `json:"ip_address,omitempty"`
	LastErrorDate                int64    `json:"last_error_date,omitempty"`
	LastErrorMessage             string   `json:"last_error_message,omitempty"`
	LastSynchronizationErrorDate int64    `json:"last_synchronization_error_date,omitempty"`
	MaxConnections               int64    `json:"max_connections,omitempty"`
	AllowedUpdates               []string `json:"allowed_updates,omitempty"`
}

// WriteAccessAllowed maps to Telegram Bot API type "WriteAccessAllowed".
type WriteAccessAllowed struct {
	FromRequest        bool   `json:"from_request,omitempty"`
	WebAppName         string `json:"web_app_name,omitempty"`
	FromAttachmentMenu bool   `json:"from_attachment_menu,omitempty"`
}

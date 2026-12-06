---
title: Error Codes
description: Error codes returned by the Solar Network API
---

# Error Codes

Every service returns errors as `{"code": "...", "error": "..."}`. The `Error` schema in the [playground](playground.md) references this shape. Category names keep the historical registry names; the mapping to the current fleet is: Passport and Padlock → Stargate identity/auth, Chat → Messager, Ring → Metoer, Develop → Blade/Express, Wallet → Stargate wallet, Sphere → Sphere.

This page is generated from the registry; the machine-readable list is in [openapi.json](/openapi.json) under `x-error-codes`.

## Generic

| Code | Name |
|------|------|
| `SERVER_ERROR` | ServerError |
| `UNKNOWN_ERROR` | Unknown |
| `VALIDATION_ERROR` | ValidationError |

## Passport

| Code | Name |
|------|------|
| `ACCOUNT_ADMIN_SPELL_EMAIL_FORBIDDEN` | AccountAdminSpellEmailForbidden |
| `ACCOUNT_ADMIN_SPELL_TYPE_REQUIRED` | AccountAdminSpellTypeRequired |
| `ACCOUNT_ADMIN_STAGE_INVALID` | AccountAdminStageInvalid |
| `ACCOUNT_FORTUNE_NOT_FOUND` | AccountFortuneNotFound |
| `ACCOUNT_MAGIC_SPELL_NOT_FOUND` | AccountMagicSpellNotFound |
| `ACCOUNT_NOT_FOUND` | AccountNotFound |
| `ACCOUNT_RELATION_ALREADY_EXISTS` | AccountRelationAlreadyExists |
| `ACCOUNT_RELATION_NOT_FOUND` | AccountRelationNotFound |
| `ACCOUNT_STATUS_AUTOMATED` | AccountStatusAutomated |
| `ACCOUNT_STATUS_BACKGROUND_NOT_FOUND` | AccountStatusBackgroundNotFound |
| `ACCOUNT_STATUS_ICON_NOT_FOUND` | AccountStatusIconNotFound |
| `FRIEND_NOT_FOUND` | FriendNotFound |
| `FRIEND_REQUEST_NOT_FOUND` | FriendRequestNotFound |
| `IP_GEO_NOT_FOUND` | IpGeoNotFound |
| `IP_GEO_NO_COORDINATES` | IpGeoNoCoordinates |
| `NFC_TAG_EXISTS` | NfcTagExists |
| `NOTABLE_DAYS_DATE_ORDER` | NotableDaysDateOrder |
| `PRESENCE_ID_OR_MANUAL_REQUIRED` | PresenceIdOrManualRequired |
| `PRESENCE_TYPE_REQUIRED` | PresenceTypeRequired |
| `REALM_ADMIN_NAME_EMPTY` | RealmAdminNameEmpty |
| `REALM_ADMIN_SLUG_CONFLICT` | RealmAdminSlugConflict |
| `REALM_ADMIN_SLUG_EMPTY` | RealmAdminSlugEmpty |
| `REALM_ALREADY_MEMBER` | RealmAlreadyMember |
| `REALM_BOOST_CURRENCY_INVALID` | RealmBoostCurrencyInvalid |
| `REALM_BOOST_MEMBER_REQUIRED` | RealmBoostMemberRequired |
| `REALM_CREATE_NAME_REQUIRED` | RealmCreateNameRequired |
| `REALM_CREATE_SLUG_REQUIRED` | RealmCreateSlugRequired |
| `REALM_DELETE_OWNER_ONLY` | RealmDeleteOwnerOnly |
| `REALM_INVITE_BLOCKED` | RealmInviteBlocked |
| `REALM_INVITE_BOOST_REQUIRED` | RealmInviteBoostRequired |
| `REALM_INVITE_HIGHER_PERMISSION` | RealmInviteHigherPermission |
| `REALM_JOIN_COMMUNITY_ONLY` | RealmJoinCommunityOnly |
| `REALM_LABELS_BOOST_REQUIRED` | RealmLabelsBoostRequired |
| `REALM_LABELS_PERMISSION` | RealmLabelsPermission |
| `REALM_LEAVE_OWN_FORBIDDEN` | RealmLeaveOwnForbidden |
| `REALM_MEMBER_VIEW_NOT_ALLOWED` | RealmMemberViewNotAllowed |
| `REALM_MOD_LOGS_NOT_ALLOWED` | RealmModLogsNotAllowed |
| `REALM_PERMS_MANAGE_NOT_ALLOWED` | RealmPermsManageNotAllowed |
| `REALM_PROFILE_BOOST_REQUIRED` | RealmProfileBoostRequired |
| `REALM_PROMOTE_BOOST_REQUIRED` | RealmPromoteBoostRequired |
| `REALM_QUOTA_EXCEEDED` | RealmQuotaExceeded |
| `REALM_REMOVE_MEMBER_NOT_ALLOWED` | RealmRemoveMemberNotAllowed |
| `REALM_SET_OWNER_FORBIDDEN` | RealmSetOwnerForbidden |
| `REALM_SLUG_CONFLICT` | RealmSlugConflict |
| `REALM_UPDATE_NOT_ALLOWED` | RealmUpdateNotAllowed |
| `REALM_UPDATE_ROLE_NOT_ALLOWED` | RealmUpdateRoleNotAllowed |
| `REALM_USER_NOT_FOUND` | RealmUserNotFound |
| `REALM_VIEW_NOT_ALLOWED` | RealmViewNotAllowed |
| `REWIND_NOT_FOUND` | RewindNotFound |
| `TICKET_MESSAGE_NOT_FOUND` | TicketMessageNotFound |
| `TICKET_NOT_FOUND` | TicketNotFound |

## Padlock

| Code | Name |
|------|------|
| `ACCOUNT_EMAIL_TAKEN` | AccountEmailTaken |
| `ACCOUNT_NAME_TAKEN` | AccountNameTaken |
| `API_KEY_INVALID` | ApiKeyInvalid |
| `API_KEY_MISSING` | ApiKeyMissing |
| `API_KEY_NOT_FOUND` | ApiKeyNotFound |
| `APP_NOT_FOUND` | AppNotFound |
| `AUTH_ACCOUNT_NOT_FOUND` | AuthAccountNotFound |
| `AUTH_FACTOR_ALREADY_EXISTS` | AuthFactorAlreadyExists |
| `AUTH_FACTOR_INVALID` | AuthFactorInvalid |
| `AUTH_FACTOR_NOT_ENABLED` | AuthFactorNotEnabled |
| `AUTH_FACTOR_NOT_FOUND` | AuthFactorNotFound |
| `AUTH_FACTOR_NOT_TRUSTWORTHY` | AuthFactorNotTrustworthy |
| `AUTH_FACTOR_OPERATION_FAILED` | AuthFactorOperationFailed |
| `AUTH_NO_AUTH_FACTORS` | AuthNoAuthFactors |
| `AUTH_SCOPE_NOT_ALLOWED` | AuthScopeNotAllowed |
| `AUTH_SCOPE_REQUIRED` | AuthScopeRequired |
| `AUTH_SUDO_REQUIRED` | AuthSudoRequired |
| `CACHE_GROUP_REQUIRED` | CacheGroupRequired |
| `CACHE_KEY_REQUIRED` | CacheKeyRequired |
| `CONTACT_CONTENT_REQUIRED` | ContactContentRequired |
| `CONTACT_NOT_FOUND` | ContactNotFound |
| `CONTACT_VERIFICATION_FAILED` | ContactVerificationFailed |
| `DEVICE_LABEL_REQUIRED` | DeviceLabelRequired |
| `DEVICE_NOT_FOUND` | DeviceNotFound |
| `E2EE_DEVICE_ID_REQUIRED` | E2eeDeviceIdRequired |
| `E2EE_GROUP_NOT_FOUND` | E2eeGroupNotFound |
| `E2EE_KEY_NOT_FOUND` | E2eeKeyNotFound |
| `E2EE_MLS_EPOCH_MISMATCH_DEVICE` | E2eeMlsEpochMismatchDevice |
| `E2EE_MLS_STALE_EPOCH` | E2eeMlsStaleEpoch |
| `E2EE_PUBLIC_KEY_NOT_CONFIGURED` | E2eePublicKeyNotConfigured |
| `EMAIL_BODY_REQUIRED` | EmailBodyRequired |
| `EMAIL_SUBJECT_REQUIRED` | EmailSubjectRequired |
| `NOTIFICATION_BROADCAST_INVALID` | NotificationBroadcastInvalid |
| `NOTIFICATION_TARGET_REQUIRED` | NotificationTargetRequired |
| `NOTIFICATION_TOPIC_REQUIRED` | NotificationTopicRequired |
| `OIDC_APPLE_TOKEN_ERROR` | OidcAppleTokenError |
| `OIDC_APPLE_UNAVAILABLE` | OidcAppleUnavailable |
| `OIDC_CONNECTION_SAVE_ERROR` | OidcConnectionSaveError |
| `OIDC_SERVER_ERROR` | OidcServerError |
| `PASSKEY_ALREADY_REGISTERED` | PasskeyAlreadyRegistered |
| `PASSKEY_FACTOR_NOT_ENABLED` | PasskeyFactorNotEnabled |
| `PASSKEY_REGISTRATION_FAILED` | PasskeyRegistrationFailed |
| `PASSWORD_REQUIRED` | PasswordRequired |
| `PERMISSION_ADD_ERROR` | PermissionAddError |
| `PERMISSION_CACHE_CLEAR_ERROR` | PermissionCacheClearError |
| `PERMISSION_CHECK_ERROR` | PermissionCheckError |
| `PERMISSION_GROUP_ADD_ERROR` | PermissionGroupAddError |
| `PERMISSION_GROUP_KEY_CONFLICT` | PermissionGroupKeyConflict |
| `PERMISSION_GROUP_KEY_EMPTY` | PermissionGroupKeyEmpty |
| `PERMISSION_GROUP_LIST_ERROR` | PermissionGroupListError |
| `PERMISSION_GROUP_REMOVE_ERROR` | PermissionGroupRemoveError |
| `PERMISSION_LIST_ERROR` | PermissionListError |
| `PERMISSION_REMOVE_ERROR` | PermissionRemoveError |
| `PUNISHMENT_NOT_FOUND` | PunishmentNotFound |
| `QR_AUTH_CHALLENGE_NOT_FOUND` | QrAuthChallengeNotFound |
| `QR_CHALLENGE_EXPIRED` | QrChallengeExpired |
| `QR_CHALLENGE_NOT_FOUND` | QrChallengeNotFound |
| `QR_CHALLENGE_NOT_PENDING` | QrChallengeNotPending |
| `QR_FACTOR_NOT_ENABLED` | QrFactorNotEnabled |
| `STATS_PRECISION_INVALID` | StatsPrecisionInvalid |
| `STATS_SINCE_FUTURE` | StatsSinceFuture |
| `SUSPEND_TYPE_UNSUPPORTED` | SuspendTypeUnsupported |

## Chat

| Code | Name |
|------|------|
| `CHAT_CALL_JOIN_TIMED_OUT` | CallJoinTimedOut |
| `CHAT_CALL_KICK_ADMIN_ONLY` | CallKickAdminOnly |
| `CHAT_CALL_KICK_OWNER_FORBIDDEN` | CallKickOwnerForbidden |
| `CHAT_CALL_MEMBER_REQUIRED` | CallMemberRequired |
| `CHAT_CALL_SESSION_NOT_CONFIGURED` | CallSessionNotConfigured |
| `CHAT_CALL_TARGET_NOT_FOUND` | CallTargetNotFound |
| `CHAT_CALL_TRACK_NOT_AVAILABLE` | CallTrackNotAvailable |
| `CHAT_CALL_VIEW_PARTICIPANTS_NOT_ALLOWED` | CallViewParticipantsNotAllowed |
| `CHAT_E2EE_ALREADY_ENABLED` | E2eeAlreadyEnabled |
| `CHAT_E2EE_DM_MEMBER_LIMIT` | E2eeDmMemberLimit |
| `CHAT_E2EE_LEGACY_MODE_FORBIDDEN` | E2eeLegacyModeForbidden |
| `CHAT_E2EE_MLS_ENABLE_ENDPOINT_REQUIRED` | E2eeMlsEnableEndpointRequired |
| `CHAT_E2EE_MLS_EPOCH_MISMATCH` | E2eeMlsEpochMismatch |
| `CHAT_E2EE_MLS_GROUP_NOT_READY` | E2eeMlsGroupNotReady |
| `CHAT_E2EE_MLS_STATE_UNAVAILABLE` | E2eeMlsStateUnavailable |
| `CHAT_E2EE_MODE_INVALID_FOR_ROOM` | E2eeModeInvalidForRoom |
| `CHAT_E2EE_PLACEHOLDER_NOT_SUPPORTED` | E2eePlaceholderNotSupported |
| `CHAT_E2EE_VOICE_NOT_SUPPORTED_V1` | E2eeVoiceNotSupportedV1 |
| `CHAT_MESSAGE_EMPTY` | MessageEmpty |
| `CHAT_MESSAGE_FORWARD_NOT_FOUND` | MessageForwardNotFound |
| `CHAT_MESSAGE_FUND_INVALID` | MessageFundInvalid |
| `CHAT_MESSAGE_FUND_NOT_FOUND` | MessageFundNotFound |
| `CHAT_MESSAGE_FUND_NOT_OWNED` | MessageFundNotOwned |
| `CHAT_MESSAGE_PLACEHOLDER_INVALID` | MessagePlaceholderInvalid |
| `CHAT_MESSAGE_POLL_INVALID` | MessagePollInvalid |
| `CHAT_MESSAGE_POLL_NOT_FOUND` | MessagePollNotFound |
| `CHAT_MESSAGE_REACTION_SUBSCRIPTION_REQUIRED` | MessageReactionSubscriptionRequired |
| `CHAT_MESSAGE_REDIRECT_E2EE_NOT_SUPPORTED` | MessageRedirectE2eeNotSupported |
| `CHAT_MESSAGE_REDIRECT_MAX` | MessageRedirectMax |
| `CHAT_MESSAGE_REDIRECT_MIN` | MessageRedirectMin |
| `CHAT_MESSAGE_REDIRECT_NOT_FOUND` | MessageRedirectNotFound |
| `CHAT_MESSAGE_REDIRECT_PERMISSION` | MessageRedirectPermission |
| `CHAT_MESSAGE_REDIRECT_SINGLE_CHAT` | MessageRedirectSingleChat |
| `CHAT_MESSAGE_REDIRECT_SOURCE_E2EE` | MessageRedirectSourceE2ee |
| `CHAT_MESSAGE_REDIRECT_TYPE` | MessageRedirectType |
| `CHAT_MESSAGE_REPLY_NOT_FOUND` | MessageReplyNotFound |
| `CHAT_MESSAGE_SEND_NOT_ALLOWED` | MessageSendNotAllowed |
| `CHAT_MESSAGE_TIMED_OUT` | MessageTimedOut |
| `CHAT_MLS_GROUP_NOT_CONFIGURED` | MlsGroupNotConfigured |
| `CHAT_MLS_NOT_ENABLED` | MlsNotEnabled |
| `CHAT_MLS_PIN_NOT_ALLOWED` | MlsPinNotAllowed |
| `CHAT_MLS_UNPIN_NOT_ALLOWED` | MlsUnpinNotAllowed |
| `CHAT_ROOM_ALREADY_MEMBER` | RoomAlreadyMember |
| `CHAT_ROOM_BACKGROUND_NOT_FOUND` | RoomBackgroundNotFound |
| `CHAT_ROOM_BLOCKED_USER` | RoomBlockedUser |
| `CHAT_ROOM_BOT_NO_CHAT` | RoomBotNoChat |
| `CHAT_ROOM_DM_EXISTS_EXISTS` | RoomDmExists |
| `CHAT_ROOM_DM_MLS_NOT_ALLOWED` | RoomDmMlsNotAllowed |
| `CHAT_ROOM_DM_UPDATE_NOT_ALLOWED` | RoomDmUpdateNotAllowed |
| `CHAT_ROOM_E2EE_LEGACY_REMOVED` | RoomE2eeLegacyRemoved |
| `CHAT_ROOM_GROUP_MOVE_FAILED` | RoomGroupMoveFailed |
| `CHAT_ROOM_INVITE_NOT_ALLOWED` | RoomInviteNotAllowed |
| `CHAT_ROOM_JOIN_NOT_ALLOWED` | RoomJoinNotAllowed |
| `CHAT_ROOM_LEAVE_OWN_FORBIDDEN` | RoomLeaveOwnForbidden |
| `CHAT_ROOM_MLS_ENABLE_NOT_ALLOWED` | RoomMlsEnableNotAllowed |
| `CHAT_ROOM_NAME_REQUIRED` | RoomNameRequired |
| `CHAT_ROOM_NOT_MEMBER` | RoomNotMember |
| `CHAT_ROOM_OWNERSHIP_MLS_REQUIRED` | RoomOwnershipMlsRequired |
| `CHAT_ROOM_OWNERSHIP_REQUIRED` | RoomOwnershipRequired |
| `CHAT_ROOM_PICTURE_NOT_FOUND` | RoomPictureNotFound |
| `CHAT_ROOM_REALM_LINK_NOT_ALLOWED` | RoomRealmLinkNotAllowed |
| `CHAT_ROOM_TIMEOUT_DM_FORBIDDEN` | RoomTimeoutDmForbidden |
| `CHAT_ROOM_TIMEOUT_FUTURE_REQUIRED` | RoomTimeoutFutureRequired |
| `CHAT_ROOM_TIMEOUT_NOT_ALLOWED` | RoomTimeoutNotAllowed |
| `CHAT_ROOM_TRANSFER_NOT_ALLOWED` | RoomTransferNotAllowed |
| `CHAT_ROOM_UPDATE_NOT_ALLOWED` | RoomUpdateNotAllowed |
| `CHAT_ROOM_USER_NOT_FOUND` | RoomUserNotFound |

## Sphere

| Code | Name |
|------|------|
| `ACCOUNT_FEDIVERSE_NOT_ENABLED` | AccountFediverseNotEnabled |
| `ACCOUNT_PUBLISHER_NOT_MEMBER` | AccountPublisherNotMember |
| `ACTIVITYPUB_ACTOR_NOT_FOUND` | ActivityPubActorNotFound |
| `ACTIVITYPUB_INVALID_CONTENT_TYPE` | ActivityPubInvalidContentType |
| `ACTIVITYPUB_KEY_NOT_FOUND` | ActivityPubKeyNotFound |
| `ACTIVITYPUB_NO_FEDIVERSE_PUBLISHER` | ActivityPubNoFediversePublisher |
| `ACTIVITYPUB_PUBLISHER_NOT_FOUND` | ActivityPubPublisherNotFound |
| `AUTOMOD_RULE_NOT_FOUND` | AutomodRuleNotFound |
| `FEDIVERSE_KEY_REGEN_FAILED` | FediverseKeyRegenFailed |
| `FEDIVERSE_KEY_REGEN_NO_PUBLISHER` | FediverseKeyRegenNoPublisher |
| `LIVE_STREAM_CHAT_MODERATE_NOT_ALLOWED` | LiveStreamChatModerateNotAllowed |
| `LIVE_STREAM_CREATE_NOT_ALLOWED` | LiveStreamCreateNotAllowed |
| `LIVE_STREAM_DELETE_NOT_ALLOWED` | LiveStreamDeleteNotAllowed |
| `LIVE_STREAM_EGRESS_ADMIN_ONLY` | LiveStreamEgressAdminOnly |
| `LIVE_STREAM_EGRESS_MANAGE_NOT_ALLOWED` | LiveStreamEgressManageNotAllowed |
| `LIVE_STREAM_END_NOT_ALLOWED` | LiveStreamEndNotAllowed |
| `LIVE_STREAM_HLS_ADMIN_ONLY` | LiveStreamHlsAdminOnly |
| `LIVE_STREAM_HLS_MANAGE_NOT_ALLOWED` | LiveStreamHlsManageNotAllowed |
| `LIVE_STREAM_START_NOT_ALLOWED` | LiveStreamStartNotAllowed |
| `LIVE_STREAM_THUMBNAIL_NOT_ALLOWED` | LiveStreamThumbnailNotAllowed |
| `LIVE_STREAM_TIMEOUT_NOT_ALLOWED` | LiveStreamTimeoutNotAllowed |
| `LIVE_STREAM_UPDATE_NOT_ALLOWED` | LiveStreamUpdateNotAllowed |
| `LIVE_STREAM_USER_MUTED` | LiveStreamUserMuted |
| `POST_ADMIN_ALREADY_LOCKED` | PostAdminAlreadyLocked |
| `POST_ADMIN_NOT_LOCKED` | PostAdminNotLocked |
| `POST_ADMIN_REALM_ALREADY_REMOVED` | PostAdminRealmAlreadyRemoved |
| `POST_ADMIN_REALM_NOT_LINKED` | PostAdminRealmNotLinked |
| `POST_ADMIN_SHADOWBAN_CLEAR_WITH_DELETE` | PostAdminShadowbanClearWithDelete |
| `POST_BATCH_DELETE_PARTIAL` | PostBatchDeletePartial |
| `POST_BATCH_EDIT_PARTIAL` | PostBatchEditPartial |
| `POST_BLOG_URL_REQUIRED` | PostBlogUrlRequired |
| `POST_BOOST_ALREADY` | PostBoostAlready |
| `POST_BOOST_NOT_ALLOWED` | PostBoostNotAllowed |
| `POST_BOOST_NO_ACTOR` | PostBoostNoActor |
| `POST_BOOST_PUBLISHER_REQUIRED` | PostBoostPublisherRequired |
| `POST_CATEGORY_NOT_FOUND` | PostCategoryNotFound |
| `POST_CATEGORY_SLUG_CONFLICT` | PostCategorySlugConflict |
| `POST_CATEGORY_SLUG_EMPTY` | PostCategorySlugEmpty |
| `POST_CATEGORY_SLUG_REQUIRED` | PostCategorySlugRequired |
| `POST_CATEGORY_SUBSCRIPTION_NOT_FOUND` | PostCategorySubscriptionNotFound |
| `POST_COLLECTION_MANAGE_NOT_ALLOWED` | PostCollectionManageNotAllowed |
| `POST_COLLECTION_NOT_FOUND` | PostCollectionNotFound |
| `POST_COLLECTION_ORDERING_NOT_SUPPORTED` | PostCollectionOrderingNotSupported |
| `POST_COLLECTION_SUBSCRIPTION_NOT_FOUND` | PostCollectionSubscriptionNotFound |
| `POST_DELETE_NOT_ALLOWED` | PostDeleteNotAllowed |
| `POST_DOMAIN_NOT_VERIFIED` | PostDomainNotVerified |
| `POST_DRAFT_ONLY` | PostDraftOnly |
| `POST_EDITOR_REQUIRED` | PostEditorRequired |
| `POST_EDIT_NOT_ALLOWED` | PostEditNotAllowed |
| `POST_LOCKED` | PostLocked |
| `POST_MODERATE_NOT_ALLOWED` | PostModerateNotAllowed |
| `POST_NOT_FOUND` | PostNotFound |
| `POST_PUBLISH_NOT_ALLOWED` | PostPublishNotAllowed |
| `POST_REALM_ALREADY_REMOVED` | PostRealmAlreadyRemoved |
| `POST_REALM_MEMBER_REQUIRED` | PostRealmMemberRequired |
| `POST_REALM_NOT_LINKED` | PostRealmNotLinked |
| `POST_SEMANTIC_SEARCH_UNAVAILABLE` | PostSemanticSearchUnavailable |
| `POST_SUBSCRIPTION_NOT_FOUND` | PostSubscriptionNotFound |
| `POST_TAG_EVENT_INVALID` | PostTagEventInvalid |
| `POST_TAG_MANAGER_REQUIRED` | PostTagManagerRequired |
| `POST_TAG_NOT_FOUND` | PostTagNotFound |
| `POST_TAG_NOT_OWNED_BY_PUBLISHER` | PostTagNotOwnedByPublisher |
| `POST_TAG_OWNER_PUBLISHER_NOT_FOUND` | PostTagOwnerPublisherNotFound |
| `POST_TAG_OWNER_REQUIRED` | PostTagOwnerRequired |
| `POST_TAG_PUBLISHER_REQUIRED` | PostTagPublisherRequired |
| `POST_TRANSFER_NOT_ALLOWED` | PostTransferNotAllowed |
| `POST_UNBOOST_PUBLISHER_REQUIRED` | PostUnboostPublisherRequired |
| `PUBLISHER_ADD_DOMAINS_NOT_ALLOWED` | PublisherAddDomainsNotAllowed |
| `PUBLISHER_ADMIN_NAME_CONFLICT` | PublisherAdminNameConflict |
| `PUBLISHER_ADMIN_NAME_EMPTY` | PublisherAdminNameEmpty |
| `PUBLISHER_DELETE_OWNER_ONLY` | PublisherDeleteOwnerOnly |
| `PUBLISHER_DOMAINS_RECHECK_NOT_ALLOWED` | PublisherDomainsRecheckNotAllowed |
| `PUBLISHER_DOMAIN_CONFLICT` | PublisherDomainConflict |
| `PUBLISHER_EDITOR_REQUIRED` | PublisherEditorRequired |
| `PUBLISHER_FOLLOW_VIEW_NOT_ALLOWED` | PublisherFollowViewNotAllowed |
| `PUBLISHER_MANAGER_REQUIRED` | PublisherManagerRequired |
| `PUBLISHER_MEMBER_REQUIRED` | PublisherMemberRequired |
| `PUBLISHER_NAME_CONFLICT` | PublisherNameConflict |
| `PUBLISHER_NAME_EMPTY` | PublisherNameEmpty |
| `PUBLISHER_NOT_FOUND` | PublisherNotFound |
| `PUBLISHER_QUOTA_EXCEEDED` | PublisherQuotaExceeded |
| `PUBLISHER_REMOVE_DOMAINS_NOT_ALLOWED` | PublisherRemoveDomainsNotAllowed |
| `PUBLISHER_SHADOWBAN_CLEAR_WITH_DELETE` | PublisherShadowbanClearWithDelete |
| `PUBLISHER_SUBSCRIPTION_ERROR` | PublisherSubscriptionError |
| `PUBLISHER_SUBSCRIPTION_MANAGE_NOT_ALLOWED` | PublisherSubscriptionManageNotAllowed |
| `PUBLISHER_VIEW_ADS_NOT_ALLOWED` | PublisherViewAdsNotAllowed |
| `PUBLISHER_VIEW_DOMAINS_NOT_ALLOWED` | PublisherViewDomainsNotAllowed |
| `PUBLISHER_VIEW_STATS_NOT_ALLOWED` | PublisherViewStatsNotAllowed |
| `READER_NOT_FOUND` | ReaderNotFound |
| `STICKER_IDS_NOT_FOUND_IN_PACK` | StickerIdsNotFoundInPack |
| `STICKER_IDS_REQUIRED` | StickerIdsRequired |
| `STICKER_IMAGE_NOT_FOUND` | StickerImageNotFound |
| `STICKER_IMAGE_REQUIRED` | StickerImageRequired |
| `STICKER_NOT_FOUND` | StickerNotFound |
| `STICKER_NOT_IN_PACK` | StickerNotInPack |
| `STICKER_OWNERSHIP_NOT_FOUND` | StickerOwnershipNotFound |
| `STICKER_PACK_DELETE_NOT_ALLOWED` | StickerPackDeleteNotAllowed |
| `STICKER_PACK_FULL` | StickerPackFull |
| `STICKER_PACK_ICON_NOT_FOUND` | StickerPackIconNotFound |
| `STICKER_PACK_NAME_REQUIRED` | StickerPackNameRequired |
| `STICKER_PACK_NOT_FOUND` | StickerPackNotFound |
| `STICKER_PACK_PREFIX_ASCII_ONLY` | StickerPackPrefixAsciiOnly |
| `STICKER_PACK_PREFIX_REQUIRED` | StickerPackPrefixRequired |
| `STICKER_PACK_PUBLISHER_NOT_MEMBER` | StickerPackPublisherNotMember |
| `STICKER_PACK_UPDATE_NOT_ALLOWED` | StickerPackUpdateNotAllowed |
| `STICKER_SIZE_OR_MODE_REQUIRED` | StickerSizeOrModeRequired |
| `STICKER_SLUG_ASCII_ONLY` | StickerSlugAsciiOnly |
| `STICKER_SLUG_ASCII_REQUIRED` | StickerSlugAsciiRequired |
| `STICKER_SLUG_REQUIRED` | StickerSlugRequired |
| `SURVEY_ARCHIVE_NOT_ALLOWED` | SurveyArchiveNotAllowed |
| `SURVEY_CLONE_NOT_ALLOWED` | SurveyCloneNotAllowed |
| `SURVEY_DELETE_ERROR` | SurveyDeleteError |
| `SURVEY_DELETE_NOT_ALLOWED` | SurveyDeleteNotAllowed |
| `SURVEY_FEEDBACK_NOT_ALLOWED` | SurveyFeedbackNotAllowed |
| `SURVEY_NOT_FOUND` | SurveyNotFound |
| `SURVEY_PUBLISHER_NOT_FOUND` | SurveyPublisherNotFound |
| `SURVEY_PUBLISH_NOT_ALLOWED` | SurveyPublishNotAllowed |
| `SURVEY_SUBSCRIPTION_NOT_FOUND` | SurveySubscriptionNotFound |
| `TIMELINE_COLLECTION_NOT_FOUND` | TimelineCollectionNotFound |
| `TIMELINE_INVALID_CURSOR` | TimelineInvalidCursor |
| `TIMELINE_INVALID_KIND_DISCOVERY` | TimelineInvalidKindDiscovery |
| `TIMELINE_INVALID_KIND_FEEDBACK` | TimelineInvalidKindFeedback |
| `TIMELINE_INVALID_KIND_RESET` | TimelineInvalidKindReset |
| `TIMELINE_INVALID_KIND_WEIGHTS` | TimelineInvalidKindWeights |
| `TIMELINE_INVALID_MODE` | TimelineInvalidMode |
| `TIMELINE_PUBLISHER_NOT_FOUND` | TimelinePublisherNotFound |
| `TRANSLATION_SUBSCRIPTION_REQUIRED` | TranslationSubscriptionRequired |
| `WEBFINGER_ACCOUNT_INVALID` | WebFingerAccountInvalid |
| `WEBFINGER_RESOURCE_INVALID` | WebFingerResourceInvalid |
| `WEBFINGER_RESOURCE_REQUIRED` | WebFingerResourceRequired |

## Wallet

| Code | Name |
|------|------|
| `WALLET_DIRECTION_INVALID` | DirectionInvalid |
| `WALLET_EXPIRATION_HOURS_INVALID` | ExpirationHoursInvalid |
| `WALLET_FUND_NOT_FOUND` | FundNotFound |
| `WALLET_FUND_NOT_RAISING` | FundNotRaising |
| `WALLET_ID_OR_ACCOUNT_ID_REQUIRED` | WalletIdOrAccountIdRequired |
| `WALLET_MERCHANT_PAYOUT_NOT_CONFIGURED` | MerchantPayoutNotConfigured |
| `WALLET_MERCHANT_PAYOUT_NOT_FOUND` | MerchantPayoutNotFound |
| `WALLET_MERCHANT_WALLET_NOT_FOUND` | MerchantWalletNotFound |
| `WALLET_NOT_CREATED` | NotCreated |
| `WALLET_NOT_FOUND` | NotFound |
| `WALLET_ORDER_CURRENCY_MISMATCH` | OrderCurrencyMismatch |
| `WALLET_ORDER_INVALID_CLIENT` | OrderInvalidClient |
| `WALLET_ORDER_MERCHANT_PAYOUT_NOT_CONFIGURED` | OrderMerchantPayoutNotConfigured |
| `WALLET_ORDER_NOT_OWNED` | OrderNotOwned |
| `WALLET_ORDER_PAYEE_NOT_FOUND` | OrderPayeeNotFound |
| `WALLET_ORDER_PAYOUT_OWNER_FORBIDDEN` | OrderPayoutOwnerForbidden |
| `WALLET_ORDER_QUANTITY_INVALID` | OrderQuantityInvalid |
| `WALLET_ORDER_STATUS_INVALID` | OrderStatusInvalid |
| `WALLET_PAYEE_REQUIRED` | PayeeRequired |
| `WALLET_PRODUCT_NOT_FOUND` | ProductNotFound |
| `WALLET_PUBLIC_ID_DISABLED` | PublicIdDisabled |
| `WALLET_REALM_PUBLISHER_NOT_FOUND` | RealmPublisherNotFound |
| `WALLET_SUBSCRIPTION_APPLE_TOKEN_MISMATCH` | SubscriptionAppleTokenMismatch |
| `WALLET_SUBSCRIPTION_GIFT_NOT_FOUND` | SubscriptionGiftNotFound |
| `WALLET_TRANSFER_SAME_WALLET` | TransferSameWallet |
| `WALLET_TRANSFER_SELF_FORBIDDEN` | TransferSelfForbidden |

## Ring

| Code | Name |
|------|------|
| `EMAIL_PLAN_ADVANCE_CONFLICT` | EmailPlanAdvanceConflict |
| `EMAIL_PLAN_KEY_CONFLICT` | EmailPlanKeyConflict |
| `EMAIL_PLAN_NOT_FOUND` | EmailPlanNotFound |
| `EMAIL_PLAN_PAUSE_CONFLICT` | EmailPlanPauseConflict |
| `EMAIL_PLAN_RESUME_CONFLICT` | EmailPlanResumeConflict |
| `EMAIL_PLAN_VALIDATION_ERROR` | EmailPlanValidation |
| `RING_NOTIFICATION_BROADCAST_INVALID` | NotificationBroadcastInvalid |
| `RING_NOTIFICATION_DEVICE_TOKEN_REQUIRED` | NotificationDeviceTokenRequired |
| `RING_NOTIFICATION_INVALID_UP_ENDPOINT` | NotificationInvalidUpEndpoint |
| `RING_NOTIFICATION_SOP_NOT_SUPPORTED` | NotificationSopNotSupported |
| `RING_NOTIFICATION_TARGET_REQUIRED` | NotificationTargetRequired |

## Develop

| Code | Name |
|------|------|
| `DEV_APP_PRODUCT_AMOUNT_TOO_SMALL` | AppProductAmountTooSmall |
| `DEV_APP_PRODUCT_CURRENCY_REQUIRED` | AppProductCurrencyRequired |
| `DEV_APP_PRODUCT_DEVELOPER_NOT_ROLE` | AppProductDeveloperNotRole |
| `DEV_APP_PRODUCT_IDENTIFIER_CONFLICT` | AppProductIdentifierConflict |
| `DEV_APP_PRODUCT_IDENTIFIER_REQUIRED` | AppProductIdentifierRequired |
| `DEV_APP_PRODUCT_NOT_FOUND` | AppProductNotFound |
| `DEV_APP_PRODUCT_PROJECT_NOT_FOUND` | AppProductProjectNotFound |
| `DEV_BOT_ACCOUNT_API_KEY_NOT_FOUND` | BotAccountApiKeyNotFound |
| `DEV_BOT_ACCOUNT_CREATE_ERROR` | BotAccountCreateError |
| `DEV_BOT_ACCOUNT_DELETE_ERROR` | BotAccountDeleteError |
| `DEV_BOT_ACCOUNT_NOT_FOUND` | BotAccountNotFound |
| `DEV_BOT_ACCOUNT_UPDATE_ERROR` | BotAccountUpdateError |
| `DEV_CUSTOM_APP_ACCOUNT_ID_REQUIRED` | CustomAppAccountIdRequired |
| `DEV_CUSTOM_APP_CREATE_FAILED` | CustomAppCreateFailed |
| `DEV_CUSTOM_APP_NAME_SLUG_REQUIRED` | CustomAppNameSlugRequired |
| `DEV_CUSTOM_APP_NOT_FOUND` | CustomAppNotFound |
| `DEV_CUSTOM_APP_SECRET_NOT_FOUND` | CustomAppSecretNotFound |
| `DEV_CUSTOM_APP_WIDGET_KEY_CONFLICT` | CustomAppWidgetKeyConflict |
| `DEV_DEVELOPER_NOT_FOUND` | DeveloperNotFound |
| `DEV_MINI_APP_CREATE_NOT_ALLOWED` | MiniAppCreateNotAllowed |
| `DEV_MINI_APP_DELETE_FAILED` | MiniAppDeleteFailed |
| `DEV_MINI_APP_DELETE_NOT_ALLOWED` | MiniAppDeleteNotAllowed |
| `DEV_MINI_APP_LIST_NOT_ALLOWED` | MiniAppListNotAllowed |
| `DEV_MINI_APP_MANIFEST_INVALID` | MiniAppManifestInvalid |
| `DEV_MINI_APP_NOT_FOUND` | MiniAppNotFound |
| `DEV_MINI_APP_UPDATE_NOT_ALLOWED` | MiniAppUpdateNotAllowed |
| `DEV_MINI_APP_UPLOAD_NOT_ALLOWED` | MiniAppUploadNotAllowed |
| `DEV_MINI_APP_VIEW_NOT_ALLOWED` | MiniAppViewNotAllowed |
| `DEV_PROJECT_DELETE_NOT_ALLOWED` | DevProjectDeleteNotAllowed |
| `DEV_PROJECT_NOT_FOUND` | ProjectNotFound |
| `DEV_PROJECT_SLUG_NAME_REQUIRED` | DevProjectSlugNameRequired |
| `DEV_PROJECT_UPDATE_NOT_ALLOWED` | DevProjectUpdateNotAllowed |
| `DEV_QUOTA_EXCEEDED` | QuotaExceeded |

## Shared

| Code | Name |
|------|------|
| `PAGINATION_TAKE_EXCEEDED` | PaginationTakeExceeded |
| `SESSION_INTERACTIVE_REQUIRED` | SessionInteractiveRequired |

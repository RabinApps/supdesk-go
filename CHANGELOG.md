# Changelog

## 0.3.0

### Breaking

- `Messages.Update` returns `*Thread`, not `*ThreadWithMessages`. The API never sent
  `messages` in that response, so the slice was always empty.
- `MaxRequestBody` is 1,000,000, the limit the API enforces, not 1,048,576.
- Structs gained fields, so literals without field names need updating.
- Update params that can be cleared are now pointers, as they already were for posts and
  threads: `Body` and `Labels` on `ChangelogUpdateParams`, `Body` and `Excerpt` on
  `ArticleUpdateParams`, `Description` on `ArticleCategoryUpdateParams`, and `Version`,
  `Summary`, `AccessURL`, `AccessInstructions` and `FeedbackDeadline` on
  `BetaProgramUpdateParams`. Pass a pointer to the new value, or to an empty one to clear
  the field.

### Fixed

- Changelog entries, articles, article categories and beta programs can have a text field
  cleared. Before, an empty value was left out of the request.
- A retried request sends its body again. Before, a `POST` or `PATCH` retried after a 429
  or 5xx went out with an empty body.
- Connection errors are retried as documented (`GET`, `PATCH` and `DELETE`, or a `POST`
  with an idempotency key). Before, they were returned on the first failure.
- The docs for changelog labels. The API accepts only `new`, `improved` and `fixed`, in
  lowercase, and silently drops anything else.

### Added

- `Customers`: `List`, `Get`, `Create`, `Update` (including linking), `Unlink` and `Delete`.
- `Events.List`, the project's change feed.
- `Submissions` and `Feedback`: `Update`, `Delete`, `Device` on create and `DeviceContext`
  on the post.
- `Messages`: `Claim`, `Release`, `Handoff`, `ListNotes` and `AddNote`.
- `ThreadListParams` filters `Priority`, `Claimed`, `ExternalID`, `UpdatedAfter`, `Sort` and
  `Order`; `Sender`, `Priority`, `ExternalID` and `Notify` on `ThreadCreateParams`;
  `Priority` on `ThreadUpdateParams`; `Notify` on `MessageCreateParams`.
- `ThreadStatusWontFix`, and `Priority`, `ModerationStatus`, `ExternalID`,
  `ClaimedByKeyID`, `ClaimedAt` and `UpdatedAt` on `Thread`, `AgentName` on `Message`.
- `WithIdempotencyKey`, which also makes a failed `POST` safe to retry, and `WithIfMatch`.
- `CodeForbidden` is back after its removal in 0.2.0: the API returns it when a key lacks a
  scope. Also `CodeConflict`, `CodePreconditionFailed` and `APIError.Details`.
- Webhooks: `WebhookEvent.ID`, `EventPostMerged`, and `VerifyWebhookSignatureV2` and
  `ConstructEventV2`, which reject replayed deliveries.
- Constants for the 15 locales only changelog entries accept, and for beta program and
  tester statuses.

## 0.2.0

### Removed

- `CodeForbidden`. SupDesk no longer returns the `forbidden` code — write access is
  available on every plan now, and the plan gate was the only thing that raised it. Any
  `case supdesk.CodeForbidden:` or `supdesk.IsCode(err, supdesk.CodeForbidden)` will fail
  to compile; delete it. A 403 arriving from somewhere else (a proxy, a WAF, a misrouted
  request) still surfaces as the base `*supdesk.APIError` with its `Status` and `Body`
  intact, exactly as an undocumented status already does.

### Added

- `PostStatusBacklog`, usable both as a `Status` filter and as a value on the post.
- `IsPrivate` and `ModerationStatus` on `Submission` and `Feedback`, plus the new
  `ModerationStatus` type (`ModerationStatusPublished` / `Pending` / `Spam`) — every post
  created through the API now runs the same spam assessment as a portal submission. A held
  post triggers no notifications and waits in Spam & moderation in the console.
- `LocaleAR`, `LocaleHE` and `LocaleHI` — eleven locales in total. This is API-wide, not
  specific to one endpoint.

### Changed

- Writes no longer require a paid plan; the doc comments and README throughout say so.
  Creating a submission or feedback item is still metered against the monthly quota (250
  on Free), which raises an `APIError` with `Code == CodeLimitReached`.
- `IsPrivate` and `ModerationStatus` are **required** fields on `Submission` and
  `Feedback`, because the API always sends them. A hand-built struct literal using
  positional (not field-name) initialization for either type will fail to compile; add the
  two fields or switch to field-name initialization.

## 0.1.0

Initial release.

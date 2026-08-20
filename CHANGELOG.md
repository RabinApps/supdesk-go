# Changelog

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

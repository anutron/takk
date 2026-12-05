## 1. Settings page in embedded mode

- [x] 1.1 Add `embed.Options.SettingsPage`, `SettingsPage`, `HostSettings`, `HostSettingsView`, `SettingField`, `SettingOption` and `ErrInvalid`
- [x] 1.2 Add an embedded settings backend that filters the registry, overlays saved board defaults and routes `host.` keys to the host
- [x] 1.3 Show the restart notice for a host restart message without a command

## 2. Tests and docs

- [x] 2.1 Test that an embedded server serves `/settings` and its assets, links it from Decide, requires an owner session for PATCH and hides standalone-only fields
- [x] 2.2 Test host fields, saved board defaults and the unchanged default when the option is off
- [x] 2.3 Document the option in the release notes

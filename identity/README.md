# identity

Optional website member identity module for Klozon. Independent of `commerce`.

## Capabilities

- `auth`: Master switch for member identity.
- `authRegister`: Gates new member registration (`capabilitiesAll: [auth, authRegister]`).
- Six independent login methods (`capabilitiesAll: [auth, auth<Method>]`): `authGoogle`, `authGithub`, `authWechat`, `authEmailOtp`, `authSmsOtp`, `authPassword`.

## Security Guarantees

- Unique constraint `(site, provider, namespace, subject_key)` prevents cross-account takeover and concurrent binding races.
- Every session records `auth_cap_version` and `provider_cap_version`; disabling and re-enabling a method never revives older sessions.
- Passwords, OTP secrets, OAuth codes, and raw tokens never enter module parameters, receipts, logs, or outbox events.

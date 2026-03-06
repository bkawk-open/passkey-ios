# Passkey iOS

Native iOS companion app for [passkey-totp-sms](https://github.com/bkawk-open/passkey-totp-sms). Links an iPhone to an existing web account via QR code, using **Secure Enclave P-256 ECDH key exchange** to securely transfer the encryption master key. Once enrolled, the device authenticates with **Face ID + ECDSA challenge-response** — no passwords, no SMS.

## How It Works

### Enrollment (one-time setup)

1. User scans QR code from the web app with the iPhone camera
2. Face ID biometric verification
3. P-256 key pair generated inside the Secure Enclave (agreement + signing)
4. Device redeems enrol token with the server, receives `enrolId` + `enrolSecret`
5. Polls server until the web session delivers the encrypted master key via ECDH
6. Secure Enclave performs ECDH with the web's ephemeral public key
7. Master key decrypted and stored in Keychain (biometric-protected)
8. Device registered on server with signing public key

### Authentication (every login)

1. Face ID biometric verification
2. Device requests a challenge from the server
3. Secure Enclave signs the challenge with the P-256 signing key
4. Server verifies ECDSA signature, returns auth token
5. Notes decrypted client-side with master key from Keychain

### Deregistration

- Calls `DELETE /device` on the server to remove the device
- Clears all local credentials (Keychain + Secure Enclave keys)
- Returns to QR scanner for re-enrollment

## Project Structure

```
ios/bkawk/bkawk/
├── bkawkApp.swift              # App entry point, privacy screen on background
├── ContentView.swift           # State machine (loading → enrolment → auth → notes)
├── Services/
│   ├── APIClient.swift         # HTTP client for all backend endpoints
│   ├── SecureEnclaveService.swift  # SE key generation, ECDH, ECDSA signing
│   ├── CryptoService.swift     # AES-GCM encryption, HKDF key derivation, base64url
│   └── KeychainService.swift   # Biometric-protected credential storage
└── Views/
    ├── QRScannerView.swift     # Camera QR scanner with overlay and domain validation
    ├── EnrolmentView.swift     # 6-step enrollment flow with progress indicator
    ├── NotesView.swift         # E2E encrypted note editor
    └── SettingsView.swift      # Device info and deregistration
```

## Security

| Feature | Implementation |
|---------|---------------|
| Key storage | P-256 private keys in Secure Enclave; never leave hardware |
| Master key | AES-256 stored in Keychain with `kSecAttrAccessibleWhenUnlockedThisDeviceOnly` |
| Key exchange | ECDH (Secure Enclave) + AES-GCM; server never sees plaintext master key |
| Authentication | ECDSA challenge-response; challenges are single-use (atomic consumption) |
| Enrol security | `enrolSecret` (256-bit) authenticates polling and completion calls |
| QR validation | Only accepts URLs from `*.totp-sms.bkawk.com` |
| Privacy | App switcher shows lock screen overlay |
| Error handling | No sensitive data in logs; generic user-facing error messages |
| Note encryption | AES-GCM-256 client-side; server stores ciphertext only |

### Outstanding Items

| ID | Severity | Description | Effort |
|----|----------|-------------|--------|
| S1 | High | Certificate pinning via `NSPinnedDomains` or URLSession delegate | Medium |
| S2 | High | Biometric gate on auth token and SE key blob reads (`kSecAccessControlBiometryCurrentSet`) | High |
| S3 | High | Move master key out of SwiftUI view state; access on-demand from Keychain | High |

## Requirements

- iOS 17+
- iPhone with Face ID and Secure Enclave
- Xcode 16+

## Backend

The API and web app live in a separate repo: [passkey-totp-sms](https://github.com/bkawk-open/passkey-totp-sms)

API base URL: `https://api.totp-sms.bkawk.com`

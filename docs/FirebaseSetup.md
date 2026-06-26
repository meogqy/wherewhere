# Firebase / Push Setup

Remote push uses **Firebase Cloud Messaging (FCM)** on the client. The backend sends:
- **iOS** via APNs (using your Apple `.p8` key)
- **Android** via FCM HTTP v1 (using a Firebase service account JSON)

In-app notifications work without Firebase; remote push requires the steps below.

## 1. Create a Firebase project

1. [Firebase Console](https://console.firebase.google.com/) → Add project
2. Add **iOS** app — Bundle ID: `app.wherewhere.ios` (or your Runner bundle id)
3. Add **Android** app — Package: `app.wherewhere.android`
4. Download config files:
   - `GoogleService-Info.plist` → `app/ios/Runner/`
   - `google-services.json` → `app/android/app/`

## 2. FlutterFire (recommended)

```bash
dart pub global activate flutterfire_cli
cd app
flutterfire configure
```

This generates `lib/firebase_options.dart`. Update `PushService` to use:

```dart
await Firebase.initializeApp(options: DefaultFirebaseOptions.currentPlatform);
```

## 3. Backend — Android (FCM)

1. Firebase Console → Project settings → Service accounts → **Generate new private key**
2. Save JSON on the server (never commit)
3. Set environment variable:

```bash
FCM_CREDENTIALS_PATH=/secure/path/firebase-service-account.json
```

## 4. Backend — iOS (APNs)

1. Apple Developer → Keys → create APNs key (`.p8`)
2. Configure:

```bash
APNS_KEY_PATH=/secure/path/AuthKey_XXXX.p8
APNS_KEY_ID=XXXXXXXXXX
APNS_TEAM_ID=XXXXXXXXXX
APNS_TOPIC=app.wherewhere.ios
APNS_PRODUCTION=false   # true after App Store release
```

## 5. Verify

1. Start API with credentials configured
2. Login on device/simulator
3. App calls `POST /v1/devices/register` with `{ platform, push_token }`
4. Trigger SOS or geofence from a friend account — push should arrive

## Troubleshooting

| Issue | Check |
|-------|--------|
| No token on iOS | Notification permission granted; real device preferred |
| APNs sandbox vs prod | TestFlight uses production; dev builds use sandbox |
| Android build fails | `google-services.json` present under `android/app/` |
| Push not received | Backend logs; token registered in `devices` table |

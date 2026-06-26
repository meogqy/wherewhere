# In-App Purchase Setup

Subscriptions unlock **5 friends** and **unlimited geofences**.

## Product IDs

| Store | Monthly | Yearly |
|-------|---------|--------|
| App Store | `app.wherewhere.ios.monthly` | `app.wherewhere.ios.yearly` |
| Google Play | `app.wherewhere.android.monthly` | `app.wherewhere.android.yearly` |

## Backend verification

```
POST /v1/subscription/verify
```

**iOS (StoreKit 2):**
```json
{ "platform": "ios", "transaction_jws": "<signed transaction>" }
```

**Android (Play Billing):**
```json
{
  "platform": "android",
  "product_id": "app.wherewhere.android.monthly",
  "purchase_token": "...",
  "package_name": "app.wherewhere.android"
}
```

### Server credentials

| Store | Environment variable |
|-------|---------------------|
| Google Play | `GOOGLE_SERVICE_ACCOUNT_PATH` or `FCM_CREDENTIALS_PATH` (same JSON) |
| Google Play package | `PLAY_PACKAGE_NAME` (default `app.wherewhere.android`) |
| App Store | `APP_STORE_SANDBOX=true/false` |

Service account needs **Google Play Android Developer API** enabled in Google Cloud Console, and access in Play Console → Users and permissions.

## iOS local testing

1. Open `app/ios/Runner.xcworkspace` in Xcode
2. Scheme **Runner** → Edit Scheme → Run → Options → StoreKit Configuration → `Configuration/Products.storekit`
3. Or run on simulator; sandbox purchases use StoreKit config file

## Android testing

1. Create subscription products in Google Play Console (internal testing track)
2. Add license testers
3. Install build signed with upload key / use internal test track

## Dev bypass (non-production only)

```json
POST /v1/subscription/verify
{ "dev": true, "plan": "yearly" }
```

Blocked when `APP_ENV=production` unless `ALLOW_DEV_SUBSCRIPTION=true`.

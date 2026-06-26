# RaweeGo — Privacy Policy & Terms of Service

> **Version**: 1.0  
> **Effective Date**: Upon first app launch  
> **Last Updated**: June 2026  
> **Applies to**: RaweeGo mobile app (Android & iOS), web application, and backend services.

---

## PART A — TERMS AND CONDITIONS

### 1. Acceptance of Terms

By downloading, installing, or using the RaweeGo application ("App", "Service"), you ("User", "you") agree to be bound by these Terms and Conditions ("Terms"). If you do not agree to these Terms, do not use the Service.

RaweeGo ("Company", "we", "us", "our") reserves the right to update these Terms at any time. Continued use of the Service after changes constitutes acceptance of the revised Terms. We will notify users of material changes via push notification or in-app banner.

---

### 2. Description of Service

RaweeGo is a document listening platform that allows users to:
- Upload personal documents (PDF, EPUB, TXT) for AI-generated audio narration
- Listen to documents using text-to-speech technology
- Access AI-powered study tools including summaries, flashcards, and Q&A
- Download narrations for offline listening
- Bookmark and annotate content

---

### 3. Account Registration

3.1 You must create an account to use the Service. You are responsible for maintaining the confidentiality of your credentials.

3.2 You must be at least **13 years old** to create an account (16 in the European Economic Area). By creating an account, you represent that you meet this age requirement.

3.3 You agree to provide accurate and complete information during registration and to update your information as needed.

3.4 You are responsible for all activity that occurs under your account.

---

### 4. Subscription Plans & Billing

4.1 **Free Plan**: Limited to 10 documents, 100 minutes of narration, and 25 AI queries per month.

4.2 **Premium Plans**: Available as monthly or annual subscriptions. Pricing is displayed in the app and subject to change with 30 days notice.

4.3 **Free Trial**: New users may receive a 7-day free trial of Premium. Trial converts to paid subscription unless cancelled before expiry.

4.4 **Billing**: Subscriptions are billed through the applicable platform (Google Play / Apple App Store) or directly through our payment processor. All fees are non-refundable except as required by applicable law.

4.5 **Cancellation**: You may cancel at any time. Cancellation takes effect at the end of the current billing period. No refunds are issued for unused time.

4.6 **Refund Policy**: Refunds are governed by the platform store policies (Google Play / Apple App Store). We do not process refunds independently for in-app purchases.

---

### 5. User Content

5.1 **Your Content**: You retain all ownership rights to documents you upload ("User Content"). By uploading content, you grant RaweeGo a limited, non-exclusive, royalty-free license to process, store, and generate audio from your content solely for the purpose of providing the Service to you.

5.2 **Prohibited Content**: You may not upload content that:
- Infringes third-party intellectual property rights
- Contains illegal, harmful, abusive, or obscene material
- Violates any applicable laws or regulations
- Contains malware, viruses, or malicious code

5.3 **Content Removal**: We reserve the right to remove any content that violates these Terms without notice.

5.4 **Your Responsibility**: You are solely responsible for ensuring you have the right to upload and process any document you submit to the Service. RaweeGo is not responsible for copyright infringement by users.

---

### 6. Acceptable Use

You agree NOT to:
- Reverse engineer, decompile, or attempt to extract source code from the App
- Use the Service to generate audio for mass redistribution or commercial sale
- Share your account credentials with others
- Use automated tools (bots, scrapers) to interact with the Service
- Attempt to bypass subscription limits or access controls
- Use the Service in any manner that could damage, disable, or impair our servers

---

### 7. Intellectual Property

7.1 The RaweeGo application, brand, name, logo, and all original content created by us (including but not limited to the UI design, AI models, voice packs, and generated audio) are protected by intellectual property laws and remain our exclusive property.

7.2 AI-generated narrations of your uploaded content are created for your personal use only and may not be redistributed without explicit written permission.

7.3 Voice Packs licensed from third-party providers (OpenAI, ElevenLabs, Azure) are subject to their respective terms of service.

---

### 8. Service Availability & Disclaimer

8.1 We provide the Service "as is" and "as available." We do not guarantee uninterrupted or error-free operation.

8.2 We are not responsible for any loss of data, content, or service interruptions caused by events outside our reasonable control (force majeure, third-party outages, etc.).

8.3 **Offline Mode**: The Device TTS feature uses your device's built-in text-to-speech engine, which is provided by your device manufacturer or OS and is not operated or warranted by RaweeGo.

---

### 9. Termination

9.1 We may suspend or terminate your account at any time for violation of these Terms.

9.2 You may delete your account at any time via Settings → Account → Delete Account. Upon deletion, all your data (documents, narrations, bookmarks) will be permanently deleted within 30 days.

9.3 Termination does not affect any rights or obligations that arose prior to termination.

---

### 10. Governing Law

These Terms are governed by the laws of [Your Jurisdiction]. Any disputes shall be resolved in the courts of [Your Jurisdiction], and you consent to personal jurisdiction therein.

---

## PART B — PRIVACY POLICY

### 11. Information We Collect

#### 11.1 Information You Provide

| Data | Purpose |
|---|---|
| Email address | Account creation and authentication |
| Display name | Personalization |
| Uploaded documents | Core service — audio generation |
| Bookmarks and notes | Service features |
| Subscription information | Billing (processed by platform stores) |

#### 11.2 Information Collected Automatically

| Data | Purpose |
|---|---|
| Device push token | Push notifications |
| App usage events | Product analytics and improvement |
| Listening statistics | Streak tracking, weekly digest |
| Crash reports (Sentry) | Bug fixing and stability |
| IP address | Security, rate limiting |

#### 11.3 Information We Do NOT Collect

- We do not collect or sell biometric data
- We do not track your location
- We do not read documents you have not uploaded to RaweeGo
- We do not share your documents or audio with advertisers

---

### 12. How We Use Your Information

| Purpose | Legal Basis |
|---|---|
| Providing the core document listening service | Contract performance |
| Processing uploaded documents for narration | Contract performance |
| Sending transactional notifications (document ready, billing) | Contract performance |
| Sending optional reminders (streaks, weekly digest) | Consent (opt-in) |
| Improving the AI models and service quality | Legitimate interest |
| Fraud prevention and security | Legitimate interest |
| Compliance with legal obligations | Legal obligation |

---

### 13. Data Storage & Retention

13.1 **Documents**: Stored in Supabase Storage (hosted on AWS). Documents are retained as long as your account is active. On account deletion, documents are permanently deleted within 30 days.

13.2 **Generated Audio**: Audio chunks are stored in cloud storage and deleted when the associated narration or account is deleted.

13.3 **Account Data**: Retained for the duration of your account plus 30 days after deletion.

13.4 **Analytics Data**: Aggregated, anonymized analytics may be retained for up to 2 years.

13.5 **Security**: All data is encrypted at rest (AES-256) and in transit (TLS 1.3). JWT tokens are short-lived (1 hour). Refresh tokens are stored in device SecureStore.

---

### 14. Data Sharing

We share your data only in the following circumstances:

| Recipient | Data Shared | Purpose |
|---|---|---|
| Supabase | Account data, documents, audio | Database and storage hosting |
| OpenAI / ElevenLabs / Azure | Document text chunks | Audio narration generation |
| Sentry | Crash reports (no PII) | Error tracking |
| Expo | Push tokens | Notification delivery |
| RevenueCat | Subscription status | Billing management |
| Law enforcement | As required by law | Legal compliance |

We do **not** sell your personal data to any third party.

---

### 15. Your Rights

Depending on your jurisdiction, you may have the following rights:

| Right | How to Exercise |
|---|---|
| Access your data | Settings → Account → Export My Data |
| Correct inaccurate data | Settings → Edit Profile |
| Delete your account and data | Settings → Account → Delete Account |
| Withdraw consent for analytics | Settings → Privacy → Analytics |
| Opt out of marketing notifications | Settings → Notifications |
| Data portability | Contact privacy@raweego.com |

For GDPR (EU users) or CCPA (California users) requests, contact: **privacy@raweego.com**

We will respond within **30 days**.

---

### 16. Children's Privacy

The Service is not directed at children under 13 (16 in EEA). We do not knowingly collect personal information from children. If we become aware that a child has provided us with personal information, we will delete it promptly. Contact privacy@raweego.com to report concerns.

---

### 17. Cookies & Tracking (Web Application)

The web version of RaweeGo uses:
- **Strictly necessary cookies**: Session management (cannot be disabled)
- **Analytics cookies**: Usage analytics (opt-out available)
- **No advertising cookies**: We do not use third-party advertising trackers

---

### 18. Changes to This Policy

We may update this Privacy Policy from time to time. We will notify you of significant changes via in-app notification. Continued use of the Service after the effective date of changes constitutes acceptance.

---

### 19. Contact

For privacy concerns or questions:

**Email**: privacy@raweego.com  
**Address**: [Company Address]

---

## PART C — IN-APP CONSENT BANNER IMPLEMENTATION

### 20. Consent Flow (Mobile)

#### First Launch Consent Screen

Shown to all new users before account creation. Must be accepted to proceed.

```typescript
// app/consent.tsx

export default function ConsentScreen() {
  const router = useRouter();
  const [accepted, setAccepted] = useState(false);

  const handleAccept = async () => {
    await storage.set('consent_accepted_at', new Date().toISOString());
    await storage.set('consent_version', '1.0');
    router.replace('/login');
  };

  return (
    <Screen scroll>
      <Text variant="heading">Before you begin</Text>

      <ScrollView style={styles.policyScroll}>
        {/* Embedded summary of key points */}
        <ConsentSummaryCard
          title="What we collect"
          items={[
            'Your email for account creation',
            'Documents you upload for narration',
            'App usage for service improvement',
          ]}
        />
        <ConsentSummaryCard
          title="What we don't do"
          items={[
            'We never sell your data',
            'We never share your documents with advertisers',
            'We never track your location',
          ]}
        />
      </ScrollView>

      <View style={styles.links}>
        <Text onPress={() => openBrowser('https://raweego.com/privacy')}>
          Privacy Policy
        </Text>
        <Text> · </Text>
        <Text onPress={() => openBrowser('https://raweego.com/terms')}>
          Terms & Conditions
        </Text>
      </View>

      <Checkbox
        value={accepted}
        onValueChange={setAccepted}
        label="I have read and agree to the Privacy Policy and Terms & Conditions"
      />

      <Button
        title="Continue"
        onPress={handleAccept}
        disabled={!accepted}
      />
    </Screen>
  );
}
```

#### Consent Version Tracking

```typescript
// Check on app launch — re-show consent if policy updated
const consentVersion  = storage.getString('consent_version');
const currentVersion  = '1.0';
const needsConsent    = consentVersion !== currentVersion;

if (needsConsent) {
  router.replace('/consent');
}
```

#### Notification Permission (Separate Opt-In)

```typescript
// Shown after first successful listen — contextual opt-in
export function NotificationOptInBanner() {
  const [dismissed, setDismissed] = useState(false);

  if (dismissed) return null;

  return (
    <Banner
      title="Get notified when your audio is ready 🎧"
      subtitle="We'll let you know when documents finish processing."
      primaryAction={{ label: 'Allow Notifications', onPress: requestPermission }}
      secondaryAction={{ label: 'Not now', onPress: () => setDismissed(true) }}
    />
  );
}
```

### 21. MMKV Consent Keys

```typescript
const CONSENT_KEYS = {
  ACCEPTED_AT:      'consent.accepted_at',
  VERSION:          'consent.version',
  NOTIFICATIONS:    'consent.notifications',
  ANALYTICS:        'consent.analytics',
  MARKETING:        'consent.marketing',
};
```

### 22. Backend Consent Sync

```sql
-- Store consent audit trail server-side
ALTER TABLE users ADD COLUMN
  consent_accepted_at  TIMESTAMPTZ,
  consent_version      TEXT,
  analytics_opt_in     BOOLEAN DEFAULT TRUE,
  marketing_opt_in     BOOLEAN DEFAULT FALSE;
```

```
POST /api/v1/users/consent
{
  "version": "1.0",
  "accepted_at": "2026-06-19T10:00:00Z",
  "analytics": true,
  "marketing": false
}
```

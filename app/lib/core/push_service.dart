import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:package_info_plus/package_info_plus.dart';

import 'api_client.dart';

typedef PushTapHandler = void Function(String type);

@pragma('vm:entry-point')
Future<void> firebaseMessagingBackgroundHandler(RemoteMessage message) async {
  await Firebase.initializeApp();
}

/// Registers FCM token with backend and wires foreground notification UI.
class PushService {
  PushService._();
  static final PushService instance = PushService._();

  void Function(String title, String body)? onForegroundMessage;
  PushTapHandler? onNotificationTap;

  bool _initialized = false;

  Future<void> start({required String authToken}) async {
    if (_initialized) {
      await _registerToken(authToken);
      return;
    }

    try {
      await Firebase.initializeApp();
    } catch (e) {
      debugPrint('PushService: Firebase not configured ($e). See docs/FirebaseSetup.md');
      return;
    }

    FirebaseMessaging.onBackgroundMessage(firebaseMessagingBackgroundHandler);
    final messaging = FirebaseMessaging.instance;

    final settings = await messaging.requestPermission(
      alert: true,
      badge: true,
      sound: true,
    );
    if (settings.authorizationStatus == AuthorizationStatus.denied) {
      debugPrint('PushService: notification permission denied');
      return;
    }

    await _registerToken(authToken);

    messaging.onTokenRefresh.listen((token) async {
      try {
        await ApiClient.instance.registerDevice(
          authToken,
          platform: _platform,
          pushToken: token,
        );
      } catch (e) {
        debugPrint('PushService: token refresh register failed: $e');
      }
    });

    FirebaseMessaging.onMessage.listen((message) {
      final title = message.notification?.title ?? 'wherewhere';
      final body = message.notification?.body ?? '';
      onForegroundMessage?.call(title, body);
    });

    FirebaseMessaging.onMessageOpenedApp.listen((message) {
      final type = message.data['type']?.toString() ?? '';
      onNotificationTap?.call(type);
    });

    final initial = await messaging.getInitialMessage();
    if (initial != null) {
      onNotificationTap?.call(initial.data['type']?.toString() ?? '');
    }

    _initialized = true;
  }

  Future<void> _registerToken(String authToken) async {
    final token = await FirebaseMessaging.instance.getToken();
    if (token == null || token.isEmpty) return;

    String appVersion = '1.0.0';
    try {
      final info = await PackageInfo.fromPlatform();
      appVersion = info.version;
    } catch (_) {}

    await ApiClient.instance.registerDevice(
      authToken,
      platform: _platform,
      pushToken: token,
      appVersion: appVersion,
    );
  }

  String get _platform => Platform.isIOS ? 'ios' : 'android';
}

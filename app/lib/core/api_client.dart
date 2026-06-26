import 'package:dio/dio.dart';

import '../config/api_config.dart';
import '../models/models.dart';

class ApiException implements Exception {
  ApiException(this.message, {this.statusCode});

  final String message;
  final int? statusCode;

  @override
  String toString() => message;
}

class ApiClient {
  ApiClient._();

  static final ApiClient instance = ApiClient._();

  late final Dio _dio = Dio(
    BaseOptions(
      baseUrl: ApiConfig.baseUrl,
      connectTimeout: const Duration(seconds: 15),
      receiveTimeout: const Duration(seconds: 15),
      headers: {'Content-Type': 'application/json'},
    ),
  );

  Options _auth(String token) => Options(headers: {'Authorization': 'Bearer $token'});

  Future<T> _get<T>(
    String path, {
    String? token,
    required T Function(Map<String, dynamic> json) parse,
  }) async {
    try {
      final resp = await _dio.get<Map<String, dynamic>>(
        path,
        options: token != null ? _auth(token) : null,
      );
      return parse(resp.data ?? {});
    } on DioException catch (e) {
      throw _wrap(e);
    }
  }

  Future<T> _post<T>(
    String path, {
    Map<String, dynamic>? body,
    String? token,
    required T Function(Map<String, dynamic> json) parse,
  }) async {
    try {
      final resp = await _dio.post<Map<String, dynamic>>(
        path,
        data: body ?? {},
        options: token != null ? _auth(token) : null,
      );
      return parse(resp.data ?? {});
    } on DioException catch (e) {
      throw _wrap(e);
    }
  }

  Future<void> _delete(String path, {Map<String, dynamic>? body, String? token}) async {
    try {
      await _dio.delete<void>(
        path,
        data: body,
        options: token != null ? _auth(token) : null,
      );
    } on DioException catch (e) {
      throw _wrap(e);
    }
  }

  Future<T> _patch<T>(
    String path, {
    Map<String, dynamic>? body,
    String? token,
    required T Function(Map<String, dynamic> json) parse,
  }) async {
    try {
      final resp = await _dio.patch<Map<String, dynamic>>(
        path,
        data: body ?? {},
        options: token != null ? _auth(token) : null,
      );
      return parse(resp.data ?? {});
    } on DioException catch (e) {
      throw _wrap(e);
    }
  }

  ApiException _wrap(DioException e) {
    final data = e.response?.data;
    if (data is Map && data['error'] != null) {
      return ApiException(data['error'].toString(), statusCode: e.response?.statusCode);
    }
    return ApiException(e.message ?? '网络请求失败', statusCode: e.response?.statusCode);
  }

  Future<AuthResponse> register({
    required String email,
    required String password,
    String nickname = '',
  }) async {
    return _post(
      '/v1/auth/register',
      body: {
        'email': email,
        'password': password,
        if (nickname.isNotEmpty) 'nickname': nickname,
      },
      parse: AuthResponse.fromJson,
    );
  }

  Future<AuthResponse> login({required String email, required String password}) async {
    return _post(
      '/v1/auth/login',
      body: {'email': email, 'password': password},
      parse: AuthResponse.fromJson,
    );
  }

  Future<AuthUser> getMe(String token) async {
    return _get('/v1/me', token: token, parse: AuthUser.fromJson);
  }

  Future<List<FriendItem>> listFriends(String token) async {
    final resp = await _get(
      '/v1/friends',
      token: token,
      parse: (j) => j,
    );
    return (resp['friends'] as List<dynamic>)
        .map((e) => FriendItem.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<InviteResponse> createInvite(String token) async {
    return _post('/v1/friends/invites', token: token, parse: InviteResponse.fromJson);
  }

  Future<InvitePreview> previewInvite(String token, String code) async {
    return _get(
      '/v1/friends/invites/$code',
      token: token,
      parse: InvitePreview.fromJson,
    );
  }

  Future<void> acceptInvite(String token, String code) async {
    await _post(
      '/v1/friends/invites/accept',
      token: token,
      body: {'invite_code': code, 'consent': true},
      parse: (j) => j,
    );
  }

  Future<void> removeFriend(String token, String friendUserId) async {
    await _delete('/v1/friends/$friendUserId', token: token);
  }

  Future<void> uploadLocations(String token, List<Map<String, dynamic>> points) async {
    await _post(
      '/v1/locations/batch',
      token: token,
      body: {'points': points},
      parse: (j) => j,
    );
  }

  Future<void> pauseSharing(String token, {int? hours}) async {
    await _post(
      '/v1/friends/pause',
      token: token,
      body: {'duration_hours': hours},
      parse: (j) => j,
    );
  }

  Future<void> resumeSharing(String token) async {
    await _post('/v1/friends/resume', token: token, parse: (j) => j);
  }

  Future<List<GeofenceItem>> listGeofences(String token) async {
    final resp = await _get('/v1/geofences', token: token, parse: (j) => j);
    return (resp['geofences'] as List<dynamic>)
        .map((e) => GeofenceItem.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<GeofenceItem> createGeofence(
    String token, {
    required String name,
    required double lat,
    required double lng,
    int radiusM = 200,
  }) async {
    return _post(
      '/v1/geofences',
      token: token,
      body: {'name': name, 'lat': lat, 'lng': lng, 'radius_m': radiusM},
      parse: GeofenceItem.fromJson,
    );
  }

  Future<void> deleteGeofence(String token, String id) async {
    await _delete('/v1/geofences/$id', token: token);
  }

  Future<GeofenceItem> updateGeofence(
    String token,
    String id, {
    String? name,
    int? radiusM,
    bool? notifyEnter,
    bool? notifyExit,
  }) async {
    return _patch(
      '/v1/geofences/$id',
      token: token,
      body: {
        'name': ?name,
        'radius_m': ?radiusM,
        'notify_enter': ?notifyEnter,
        'notify_exit': ?notifyExit,
      },
      parse: GeofenceItem.fromJson,
    );
  }

  Future<List<NotificationItem>> listNotifications(String token) async {
    final resp = await _get('/v1/notifications', token: token, parse: (j) => j);
    return (resp['notifications'] as List<dynamic>)
        .map((e) => NotificationItem.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<void> markNotificationRead(String token, String id) async {
    await _post('/v1/notifications/$id/read', token: token, parse: (j) => j);
  }

  Future<SosAlertResponse> triggerSos(
    String token, {
    required double lat,
    required double lng,
    String message = '',
  }) async {
    return _post(
      '/v1/sos',
      token: token,
      body: {'lat': lat, 'lng': lng, 'message': message},
      parse: SosAlertResponse.fromJson,
    );
  }

  Future<void> resolveSos(String token, String alertId) async {
    await _post('/v1/sos/$alertId/resolve', token: token, parse: (j) => j);
  }

  Future<SubscriptionStatus> getSubscription(String token) async {
    return _get('/v1/subscription', token: token, parse: SubscriptionStatus.fromJson);
  }

  Future<EntitlementsInfo> verifyDevSubscription(String token) async {
    final resp = await _post(
      '/v1/subscription/verify',
      token: token,
      body: {'dev': true, 'plan': 'yearly'},
      parse: (j) => j,
    );
    return EntitlementsInfo.fromJson(resp['entitlements'] as Map<String, dynamic>);
  }

  Future<EntitlementsInfo> verifyIOSPurchase(String token, {required String transactionJws}) async {
    final resp = await _post(
      '/v1/subscription/verify',
      token: token,
      body: {'platform': 'ios', 'transaction_jws': transactionJws},
      parse: (j) => j,
    );
    return EntitlementsInfo.fromJson(resp['entitlements'] as Map<String, dynamic>);
  }

  Future<EntitlementsInfo> verifyPlayPurchase(
    String token, {
    required String productId,
    required String purchaseToken,
    String packageName = 'app.wherewhere.android',
  }) async {
    final resp = await _post(
      '/v1/subscription/verify',
      token: token,
      body: {
        'platform': 'android',
        'product_id': productId,
        'purchase_token': purchaseToken,
        'package_name': packageName,
      },
      parse: (j) => j,
    );
    return EntitlementsInfo.fromJson(resp['entitlements'] as Map<String, dynamic>);
  }

  Future<void> deleteAccount(String token) async {
    await _delete('/v1/account', token: token, body: {'confirm': true});
  }

  Future<void> registerDevice(
    String token, {
    required String platform,
    required String pushToken,
    String appVersion = '',
  }) async {
    await _post(
      '/v1/devices/register',
      token: token,
      body: {
        'platform': platform,
        'push_token': pushToken,
        if (appVersion.isNotEmpty) 'app_version': appVersion,
      },
      parse: (j) => j,
    );
  }
}

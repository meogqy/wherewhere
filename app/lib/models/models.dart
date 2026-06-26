class AuthUser {
  AuthUser({required this.id, required this.email, required this.nickname, required this.isNew});

  final String id;
  final String email;
  final String nickname;
  final bool isNew;

  factory AuthUser.fromJson(Map<String, dynamic> json) => AuthUser(
        id: json['id'].toString(),
        email: json['email'] as String,
        nickname: json['nickname'] as String,
        isNew: json['is_new'] as bool? ?? false,
      );
}

class AuthResponse {
  AuthResponse({required this.accessToken, required this.user});

  final String accessToken;
  final AuthUser user;

  factory AuthResponse.fromJson(Map<String, dynamic> json) => AuthResponse(
        accessToken: json['access_token'] as String,
        user: AuthUser.fromJson(json['user'] as Map<String, dynamic>),
      );
}

class FriendLocation {
  FriendLocation({
    required this.lat,
    required this.lng,
    this.batteryPct,
    this.networkType,
    required this.recordedAt,
    required this.stalenessSec,
  });

  final double lat;
  final double lng;
  final int? batteryPct;
  final String? networkType;
  final DateTime recordedAt;
  final int stalenessSec;

  factory FriendLocation.fromJson(Map<String, dynamic> json) => FriendLocation(
        lat: (json['lat'] as num).toDouble(),
        lng: (json['lng'] as num).toDouble(),
        batteryPct: json['battery_pct'] as int?,
        networkType: json['network_type'] as String?,
        recordedAt: DateTime.parse(json['recorded_at'] as String),
        stalenessSec: json['staleness_sec'] as int? ?? 0,
      );
}

class FriendItem {
  FriendItem({
    required this.friendshipId,
    required this.userId,
    required this.nickname,
    required this.status,
    required this.isSharing,
    this.location,
  });

  final String friendshipId;
  final String userId;
  final String nickname;
  final String status;
  final bool isSharing;
  final FriendLocation? location;

  factory FriendItem.fromJson(Map<String, dynamic> json) => FriendItem(
        friendshipId: json['friendship_id'] as String,
        userId: json['user_id'] as String,
        nickname: json['nickname'] as String,
        status: json['status'] as String,
        isSharing: json['is_sharing'] as bool? ?? false,
        location: json['location'] != null
            ? FriendLocation.fromJson(json['location'] as Map<String, dynamic>)
            : null,
      );
}

class InviteResponse {
  InviteResponse({
    required this.inviteCode,
    required this.inviteUrl,
    required this.expiresAt,
  });

  final String inviteCode;
  final String inviteUrl;
  final DateTime expiresAt;

  factory InviteResponse.fromJson(Map<String, dynamic> json) => InviteResponse(
        inviteCode: json['invite_code'] as String,
        inviteUrl: json['invite_url'] as String,
        expiresAt: DateTime.parse(json['expires_at'] as String),
      );
}

class InvitePreview {
  InvitePreview({
    required this.inviteCode,
    required this.inviter,
    required this.expiresAt,
  });

  final String inviteCode;
  final AuthUser inviter;
  final DateTime expiresAt;

  factory InvitePreview.fromJson(Map<String, dynamic> json) => InvitePreview(
        inviteCode: json['invite_code'] as String,
        inviter: AuthUser.fromJson(json['inviter'] as Map<String, dynamic>),
        expiresAt: DateTime.parse(json['expires_at'] as String),
      );
}

class GeofenceItem {
  GeofenceItem({
    required this.id,
    required this.name,
    required this.lat,
    required this.lng,
    required this.radiusM,
    required this.lastState,
    this.notifyEnter = true,
    this.notifyExit = true,
  });

  final String id;
  final String name;
  final double lat;
  final double lng;
  final int radiusM;
  final String lastState;
  final bool notifyEnter;
  final bool notifyExit;

  factory GeofenceItem.fromJson(Map<String, dynamic> json) => GeofenceItem(
        id: json['id'] as String,
        name: json['name'] as String,
        lat: (json['lat'] as num).toDouble(),
        lng: (json['lng'] as num).toDouble(),
        radiusM: json['radius_m'] as int,
        lastState: json['last_state'] as String? ?? 'unknown',
        notifyEnter: json['notify_enter'] as bool? ?? true,
        notifyExit: json['notify_exit'] as bool? ?? true,
      );
}

class NotificationItem {
  NotificationItem({
    required this.id,
    required this.type,
    required this.title,
    required this.body,
    required this.createdAt,
    this.readAt,
  });

  final String id;
  final String type;
  final String title;
  final String body;
  final DateTime createdAt;
  final DateTime? readAt;

  bool get isUnread => readAt == null;

  factory NotificationItem.fromJson(Map<String, dynamic> json) =>
      NotificationItem(
        id: json['id'] as String,
        type: json['type'] as String,
        title: json['title'] as String,
        body: json['body'] as String,
        createdAt: DateTime.parse(json['created_at'] as String),
        readAt: json['read_at'] != null
            ? DateTime.parse(json['read_at'] as String)
            : null,
      );
}

class SosAlertResponse {
  SosAlertResponse({required this.id, required this.createdAt, required this.notified});

  final String id;
  final DateTime createdAt;
  final bool notified;

  factory SosAlertResponse.fromJson(Map<String, dynamic> json) => SosAlertResponse(
        id: json['id'].toString(),
        createdAt: DateTime.parse(json['created_at'] as String),
        notified: json['notified'] as bool? ?? true,
      );
}

class EntitlementsInfo {
  EntitlementsInfo({
    required this.isMember,
    required this.maxFriends,
    required this.maxGeofences,
  });

  final bool isMember;
  final int maxFriends;
  final int maxGeofences;

  factory EntitlementsInfo.fromJson(Map<String, dynamic> json) =>
      EntitlementsInfo(
        isMember: json['is_member'] as bool? ?? false,
        maxFriends: json['max_friends'] as int? ?? 1,
        maxGeofences: json['max_geofences'] as int? ?? 1,
      );
}

class SubscriptionStatus {
  SubscriptionStatus({required this.entitlements, this.plan, this.expiresAt});

  final EntitlementsInfo entitlements;
  final String? plan;
  final DateTime? expiresAt;

  factory SubscriptionStatus.fromJson(Map<String, dynamic> json) =>
      SubscriptionStatus(
        entitlements: EntitlementsInfo.fromJson(
          json['entitlements'] as Map<String, dynamic>,
        ),
        plan: (json['subscription'] as Map<String, dynamic>?)?['plan'] as String?,
        expiresAt: (json['subscription'] as Map<String, dynamic>?)?['expires_at'] != null
            ? DateTime.parse(
                (json['subscription'] as Map<String, dynamic>)['expires_at']
                    as String,
              )
            : null,
      );
}

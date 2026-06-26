import 'package:flutter/material.dart';
import 'package:google_maps_flutter/google_maps_flutter.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../core/location_service.dart';
import '../../models/models.dart';
import '../friends/accept_invite_screen.dart';
import '../friends/invite_screen.dart';
import '../geofence/geofence_list_screen.dart';
import '../notifications/notifications_screen.dart';
import '../settings/settings_screen.dart';
import '../sos/sos_button.dart';
import '../subscription/subscription_screen.dart';

class MapHomeScreen extends StatefulWidget {
  const MapHomeScreen({super.key});

  @override
  State<MapHomeScreen> createState() => _MapHomeScreenState();
}

class _MapHomeScreenState extends State<MapHomeScreen> {
  List<FriendItem> _friends = [];
  String? _error;
  GoogleMapController? _mapController;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _bootstrap());
  }

  Future<void> _bootstrap() async {
    final session = context.read<AuthSession>();
    final location = context.read<LocationService>();
    await location.requestPermission();
    final token = session.token;
    if (token != null) {
      await location.start(token);
      await _refresh();
    }
    _maybeShowInvite();
  }

  void _maybeShowInvite() {
    final code = context.read<AuthSession>().pendingInviteCode;
    if (code != null && code.isNotEmpty) {
      context.read<AuthSession>().pendingInviteCode = null;
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => AcceptInviteScreen(inviteCode: code, onAccepted: _refresh),
        ),
      );
    }
  }

  Future<void> _refresh() async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    try {
      final friends = await ApiClient.instance.listFriends(token);
      if (mounted) {
        setState(() {
          _friends = friends;
          _error = null;
        });
      }
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.message);
    }
  }

  Set<Marker> _buildMarkers(LocationService location) {
    final markers = <Marker>{};
    final me = location.lastPosition;
    if (me != null) {
      markers.add(
        Marker(
          markerId: const MarkerId('me'),
          position: LatLng(me.latitude, me.longitude),
          infoWindow: const InfoWindow(title: '我'),
          icon: BitmapDescriptor.defaultMarkerWithHue(BitmapDescriptor.hueAzure),
        ),
      );
    }
    for (final f in _friends) {
      final loc = f.location;
      if (loc != null && f.isSharing) {
        markers.add(
          Marker(
            markerId: MarkerId(f.userId),
            position: LatLng(loc.lat, loc.lng),
            infoWindow: InfoWindow(title: f.nickname),
            icon: BitmapDescriptor.defaultMarkerWithHue(BitmapDescriptor.hueOrange),
          ),
        );
      }
    }
    return markers;
  }

  Future<void> _pause({int? hours}) async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    await ApiClient.instance.pauseSharing(token, hours: hours);
    await _refresh();
  }

  Future<void> _resume() async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    await ApiClient.instance.resumeSharing(token);
    await _refresh();
  }

  Future<void> _removeFriend(FriendItem friend) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Remove friend'),
        content: Text('Remove ${friend.nickname} from your friends?'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Remove', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;

    final token = context.read<AuthSession>().token;
    if (token == null) return;
    try {
      await ApiClient.instance.removeFriend(token, friend.userId);
      await _refresh();
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.message);
    }
  }

  @override
  Widget build(BuildContext context) {
    final location = context.watch<LocationService>();
    final initial = location.lastPosition != null
        ? LatLng(location.lastPosition!.latitude, location.lastPosition!.longitude)
        : const LatLng(39.9042, 116.4074);

    return Scaffold(
      appBar: AppBar(
        title: const Text('地图'),
        actions: [
          IconButton(
            icon: const Icon(Icons.person_add),
            onPressed: () => Navigator.of(context).push(
              MaterialPageRoute<void>(builder: (_) => const InviteScreen()),
            ),
          ),
          PopupMenuButton<String>(
            onSelected: (value) async {
              switch (value) {
                case 'geofence':
                  await Navigator.of(context).push(
                    MaterialPageRoute<void>(builder: (_) => const GeofenceListScreen()),
                  );
                case 'notifications':
                  await Navigator.of(context).push(
                    MaterialPageRoute<void>(builder: (_) => const NotificationsScreen()),
                  );
                case 'subscription':
                  await Navigator.of(context).push(
                    MaterialPageRoute<void>(builder: (_) => const SubscriptionScreen()),
                  );
                case 'settings':
                  await Navigator.of(context).push(
                    MaterialPageRoute<void>(builder: (_) => const SettingsScreen()),
                  );
                case 'pause1h':
                  await _pause(hours: 1);
                case 'resume':
                  await _resume();
              }
            },
            itemBuilder: (context) => const [
              PopupMenuItem(value: 'geofence', child: Text('地理围栏')),
              PopupMenuItem(value: 'notifications', child: Text('通知')),
              PopupMenuItem(value: 'subscription', child: Text('会员')),
              PopupMenuItem(value: 'settings', child: Text('设置')),
              PopupMenuDivider(),
              PopupMenuItem(value: 'pause1h', child: Text('暂停共享 1h')),
              PopupMenuItem(value: 'resume', child: Text('恢复共享')),
            ],
          ),
        ],
      ),
      body: Stack(
        children: [
          GoogleMap(
            initialCameraPosition: CameraPosition(target: initial, zoom: 14),
            myLocationEnabled: true,
            myLocationButtonEnabled: true,
            markers: _buildMarkers(location),
            onMapCreated: (c) => _mapController = c,
          ),
          Positioned(
            right: 16,
            bottom: 200,
            child: const SosButton(),
          ),
          DraggableScrollableSheet(
            initialChildSize: 0.22,
            minChildSize: 0.15,
            maxChildSize: 0.45,
            builder: (context, scrollController) {
              return Material(
                elevation: 8,
                borderRadius: const BorderRadius.vertical(top: Radius.circular(16)),
                child: ListView(
                  controller: scrollController,
                  padding: const EdgeInsets.all(16),
                  children: [
                    Row(
                      children: [
                        const Text('好友', style: TextStyle(fontSize: 16, fontWeight: FontWeight.bold)),
                        const Spacer(),
                        TextButton(
                          onPressed: () => Navigator.of(context).push(
                            MaterialPageRoute<void>(
                              builder: (_) => AcceptInviteScreen(onAccepted: _refresh),
                            ),
                          ),
                          child: const Text('接受邀请'),
                        ),
                      ],
                    ),
                    if (_friends.isEmpty)
                      const Text('暂无好友，点击右上角邀请', style: TextStyle(color: Colors.grey)),
                    ..._friends.map((f) {
                      final loc = f.location;
                      return ListTile(
                        contentPadding: EdgeInsets.zero,
                        title: Text(f.nickname, style: const TextStyle(fontWeight: FontWeight.w600)),
                        subtitle: Text(
                          loc != null
                              ? 'Updated ${loc.stalenessSec}s ago · 🔋${loc.batteryPct ?? 0}%'
                              : f.isSharing ? 'Waiting for location' : 'Sharing paused',
                          style: TextStyle(
                            color: loc != null && loc.stalenessSec > 300 ? Colors.orange : Colors.grey,
                          ),
                        ),
                        trailing: IconButton(
                          icon: const Icon(Icons.person_remove_outlined, size: 20),
                          tooltip: 'Remove friend',
                          onPressed: () => _removeFriend(f),
                        ),
                      );
                    }),
                    if (_error != null)
                      Text(_error!, style: const TextStyle(color: Colors.red, fontSize: 12)),
                  ],
                ),
              );
            },
          ),
        ],
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: _refresh,
        child: const Icon(Icons.refresh),
      ),
    );
  }

  @override
  void dispose() {
    _mapController?.dispose();
    super.dispose();
  }
}

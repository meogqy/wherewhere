import 'package:app_links/app_links.dart';
import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:provider/provider.dart';

import 'core/auth_session.dart';
import 'core/location_service.dart';
import 'core/push_service.dart';
import 'features/auth/auth_screen.dart';
import 'features/map/map_home_screen.dart';
import 'features/notifications/notifications_screen.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  runApp(const WhereWhereApp());
}

class WhereWhereApp extends StatefulWidget {
  const WhereWhereApp({super.key});

  @override
  State<WhereWhereApp> createState() => _WhereWhereAppState();
}

class _WhereWhereAppState extends State<WhereWhereApp> {
  final _navKey = GlobalKey<NavigatorState>();
  late final AuthSession _authSession;
  late final LocationService _locationService;
  late final AppLinks _appLinks;

  @override
  void initState() {
    super.initState();
    _authSession = AuthSession(const FlutterSecureStorage());
    _locationService = LocationService();
    _authSession.restore();
    _appLinks = AppLinks();
    _listenDeepLinks();

    PushService.instance.onForegroundMessage = (title, body) {
      final ctx = _navKey.currentContext;
      if (ctx == null) return;
      ScaffoldMessenger.of(ctx).showSnackBar(
        SnackBar(content: Text('$title\n$body')),
      );
    };
    PushService.instance.onNotificationTap = (type) {
      if (type.isEmpty) return;
      _navKey.currentState?.push(
        MaterialPageRoute<void>(builder: (_) => const NotificationsScreen()),
      );
    };
  }

  Future<void> _listenDeepLinks() async {
    final initial = await _appLinks.getInitialLink();
    _handleInviteLink(initial);
    _appLinks.uriLinkStream.listen(_handleInviteLink);
  }

  void _handleInviteLink(Uri? uri) {
    if (uri == null) return;
    final code = uri.queryParameters['code'];
    if (code != null && code.isNotEmpty) {
      _authSession.pendingInviteCode = code;
    }
  }

  @override
  void dispose() {
    _locationService.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MultiProvider(
      providers: [
        ChangeNotifierProvider<AuthSession>.value(value: _authSession),
        ChangeNotifierProvider<LocationService>.value(value: _locationService),
      ],
      child: MaterialApp(
        navigatorKey: _navKey,
        title: 'wherewhere',
        theme: ThemeData(
          colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFF2563EB)),
          useMaterial3: true,
        ),
        home: const _RootGate(),
      ),
    );
  }
}

class _RootGate extends StatefulWidget {
  const _RootGate();

  @override
  State<_RootGate> createState() => _RootGateState();
}

class _RootGateState extends State<_RootGate> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _syncPush());
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _syncPush();
  }

  Future<void> _syncPush() async {
    final session = context.read<AuthSession>();
    final token = session.token;
    if (token == null) return;
    try {
      await PushService.instance.start(authToken: token);
    } catch (e) {
      debugPrint('Push setup failed: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final session = context.watch<AuthSession>();
    if (session.isLoggedIn) {
      return const MapHomeScreen();
    }
    return const AuthScreen();
  }
}

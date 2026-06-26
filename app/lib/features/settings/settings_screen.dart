import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../core/location_service.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key});

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  String? _message;
  bool _refreshing = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _refreshProfile());
  }

  Future<void> _refreshProfile() async {
    setState(() => _refreshing = true);
    await context.read<AuthSession>().refreshProfile();
    if (mounted) setState(() => _refreshing = false);
  }

  Future<void> _deleteAccount() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Delete account'),
        content: const Text(
          'This permanently deletes your account, locations, and friend links. This cannot be undone.',
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Delete', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;

    final session = context.read<AuthSession>();
    final location = context.read<LocationService>();
    final token = session.token;
    if (token == null) return;

    try {
      await ApiClient.instance.deleteAccount(token);
      location.stop();
      await session.logout();
    } on ApiException catch (e) {
      setState(() => _message = e.message);
    }
  }

  @override
  Widget build(BuildContext context) {
    final session = context.watch<AuthSession>();
    final location = context.read<LocationService>();

    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
        actions: [
          IconButton(
            icon: _refreshing
                ? const SizedBox(
                    width: 20,
                    height: 20,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.refresh),
            onPressed: _refreshing ? null : _refreshProfile,
          ),
        ],
      ),
      body: ListView(
        children: [
          if (session.user != null) ...[
            ListTile(title: const Text('Email'), trailing: Text(session.user!.email)),
            ListTile(title: const Text('Nickname'), trailing: Text(session.user!.nickname)),
          ],
          ListTile(
            title: const Text('Sign out', style: TextStyle(color: Colors.red)),
            onTap: () async {
              location.stop();
              await session.logout();
            },
          ),
          ListTile(
            title: const Text('Delete account', style: TextStyle(color: Colors.red)),
            onTap: _deleteAccount,
          ),
          if (_message != null)
            Padding(
              padding: const EdgeInsets.all(16),
              child: Text(_message!, style: const TextStyle(color: Colors.red)),
            ),
        ],
      ),
    );
  }
}

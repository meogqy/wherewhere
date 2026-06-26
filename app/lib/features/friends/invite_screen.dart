import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:share_plus/share_plus.dart';

import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../models/models.dart';

class InviteScreen extends StatefulWidget {
  const InviteScreen({super.key});

  @override
  State<InviteScreen> createState() => _InviteScreenState();
}

class _InviteScreenState extends State<InviteScreen> {
  InviteResponse? _invite;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    try {
      final invite = await ApiClient.instance.createInvite(token);
      if (mounted) setState(() => _invite = invite);
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.message);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('邀请好友')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (_invite != null) ...[
            Text(_invite!.inviteCode, style: Theme.of(context).textTheme.headlineMedium),
            const SizedBox(height: 8),
            Text(_invite!.inviteUrl, style: Theme.of(context).textTheme.bodySmall),
            const SizedBox(height: 16),
            FilledButton(
              onPressed: () => Share.share(
                '加入 wherewhere，邀请码：${_invite!.inviteCode}\n${_invite!.inviteUrl}',
              ),
              child: const Text('分享邀请'),
            ),
          ] else if (_error == null)
            const Center(child: CircularProgressIndicator())
          else
            Text(_error!, style: const TextStyle(color: Colors.red)),
        ],
      ),
    );
  }
}

import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../models/models.dart';

class AcceptInviteScreen extends StatefulWidget {
  const AcceptInviteScreen({super.key, this.inviteCode, this.onAccepted});

  final String? inviteCode;
  final VoidCallback? onAccepted;

  @override
  State<AcceptInviteScreen> createState() => _AcceptInviteScreenState();
}

class _AcceptInviteScreenState extends State<AcceptInviteScreen> {
  late final TextEditingController _codeCtrl;
  InvitePreview? _preview;
  String? _error;
  bool _loading = false;
  bool _consent = false;

  @override
  void initState() {
    super.initState();
    _codeCtrl = TextEditingController(text: widget.inviteCode ?? '');
    if (widget.inviteCode != null && widget.inviteCode!.isNotEmpty) {
      _load(widget.inviteCode!);
    }
  }

  @override
  void dispose() {
    _codeCtrl.dispose();
    super.dispose();
  }

  Future<void> _load(String code) async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final preview = await ApiClient.instance.previewInvite(token, code.trim());
      if (mounted) {
        setState(() {
          _preview = preview;
          _loading = false;
        });
      }
    } on ApiException catch (e) {
      if (mounted) {
        setState(() {
          _error = e.message;
          _loading = false;
          _preview = null;
        });
      }
    }
  }

  Future<void> _accept() async {
    final token = context.read<AuthSession>().token;
    final code = _codeCtrl.text.trim();
    if (token == null || code.isEmpty) return;
    try {
      await ApiClient.instance.acceptInvite(token, code);
      widget.onAccepted?.call();
      if (mounted) Navigator.of(context).pop();
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('接受邀请')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            controller: _codeCtrl,
            decoration: InputDecoration(
              labelText: '邀请码',
              border: const OutlineInputBorder(),
              suffixIcon: IconButton(
                icon: const Icon(Icons.search),
                onPressed: () => _load(_codeCtrl.text),
              ),
            ),
          ),
          const SizedBox(height: 16),
          if (_loading) const Center(child: CircularProgressIndicator()),
          if (_preview != null) ...[
            Text('${_preview!.inviter.nickname} 邀请你绑定'),
            const SizedBox(height: 8),
            const Text('绑定后，你们将互相看到实时位置。'),
            const SizedBox(height: 16),
            CheckboxListTile(
              value: _consent,
              onChanged: (v) => setState(() => _consent = v ?? false),
              title: const Text('我已了解并同意位置共享'),
              controlAffinity: ListTileControlAffinity.leading,
              contentPadding: EdgeInsets.zero,
            ),
            FilledButton(
              onPressed: _consent ? _accept : null,
              child: const Text('确认绑定'),
            ),
          ],
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Text(_error!, style: const TextStyle(color: Colors.red)),
            ),
        ],
      ),
    );
  }
}

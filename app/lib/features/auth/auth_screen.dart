import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../config/api_config.dart';
import '../../core/auth_session.dart';

class AuthScreen extends StatefulWidget {
  const AuthScreen({super.key});

  @override
  State<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends State<AuthScreen> with SingleTickerProviderStateMixin {
  late final TabController _tabs;
  final _loginEmailCtrl = TextEditingController();
  final _loginPasswordCtrl = TextEditingController();
  final _regEmailCtrl = TextEditingController();
  final _regPasswordCtrl = TextEditingController();
  final _regNicknameCtrl = TextEditingController();
  bool _agreedTerms = false;
  bool _agreedPrivacy = false;

  @override
  void initState() {
    super.initState();
    _tabs = TabController(length: 2, vsync: this);
  }

  @override
  void dispose() {
    _tabs.dispose();
    _loginEmailCtrl.dispose();
    _loginPasswordCtrl.dispose();
    _regEmailCtrl.dispose();
    _regPasswordCtrl.dispose();
    _regNicknameCtrl.dispose();
    super.dispose();
  }

  bool get _canLogin =>
      _loginEmailCtrl.text.isNotEmpty &&
      _loginPasswordCtrl.text.isNotEmpty &&
      _agreedTerms &&
      _agreedPrivacy;

  bool get _canRegister =>
      _regEmailCtrl.text.isNotEmpty &&
      _regPasswordCtrl.text.length >= 8 &&
      _agreedTerms &&
      _agreedPrivacy;

  Future<void> _login() async {
    final session = context.read<AuthSession>();
    await session.login(
      email: _loginEmailCtrl.text.trim(),
      password: _loginPasswordCtrl.text,
    );
    _showSessionError(session);
  }

  Future<void> _register() async {
    final session = context.read<AuthSession>();
    await session.register(
      email: _regEmailCtrl.text.trim(),
      password: _regPasswordCtrl.text,
      nickname: _regNicknameCtrl.text.trim(),
    );
    _showSessionError(session);
  }

  void _showSessionError(AuthSession session) {
    final msg = session.errorMessage;
    if (msg != null && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
    }
  }

  Future<void> _openLegal(String path) async {
    final uri = Uri.parse(ApiConfig.legalUrl(path));
    if (!await launchUrl(uri, mode: LaunchMode.externalApplication) && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Unable to open link')),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final session = context.watch<AuthSession>();

    return Scaffold(
      appBar: AppBar(
        title: const Text('wherewhere'),
        bottom: TabBar(
          controller: _tabs,
          tabs: const [
            Tab(text: 'Sign in'),
            Tab(text: 'Register'),
          ],
        ),
      ),
      body: TabBarView(
        controller: _tabs,
        children: [
          _loginForm(session),
          _registerForm(session),
        ],
      ),
    );
  }

  Widget _loginForm(AuthSession session) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        TextField(
          controller: _loginEmailCtrl,
          keyboardType: TextInputType.emailAddress,
          autocorrect: false,
          decoration: const InputDecoration(
            labelText: 'Email',
            border: OutlineInputBorder(),
          ),
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _loginPasswordCtrl,
          obscureText: true,
          decoration: const InputDecoration(
            labelText: 'Password',
            border: OutlineInputBorder(),
          ),
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 16),
        _agreementSection(),
        const SizedBox(height: 8),
        FilledButton(
          onPressed: session.isLoading || !_canLogin ? null : _login,
          child: _loadingOrText(session.isLoading, 'Sign in'),
        ),
      ],
    );
  }

  Widget _registerForm(AuthSession session) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        TextField(
          controller: _regEmailCtrl,
          keyboardType: TextInputType.emailAddress,
          autocorrect: false,
          decoration: const InputDecoration(
            labelText: 'Email',
            border: OutlineInputBorder(),
          ),
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _regPasswordCtrl,
          obscureText: true,
          decoration: const InputDecoration(
            labelText: 'Password (8+ chars, letters & numbers)',
            border: OutlineInputBorder(),
          ),
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _regNicknameCtrl,
          decoration: const InputDecoration(
            labelText: 'Nickname (optional)',
            border: OutlineInputBorder(),
          ),
        ),
        const SizedBox(height: 16),
        _agreementSection(),
        const SizedBox(height: 8),
        FilledButton(
          onPressed: session.isLoading || !_canRegister ? null : _register,
          child: _loadingOrText(session.isLoading, 'Create account'),
        ),
      ],
    );
  }

  Widget _agreementSection() {
    return Column(
      children: [
        CheckboxListTile(
          value: _agreedTerms,
          onChanged: (v) => setState(() => _agreedTerms = v ?? false),
          title: Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              const Text('I agree to the '),
              GestureDetector(
                onTap: () => _openLegal('terms.html'),
                child: const Text('Terms', style: TextStyle(color: Colors.blue)),
              ),
            ],
          ),
          controlAffinity: ListTileControlAffinity.leading,
          contentPadding: EdgeInsets.zero,
        ),
        CheckboxListTile(
          value: _agreedPrivacy,
          onChanged: (v) => setState(() => _agreedPrivacy = v ?? false),
          title: Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              const Text('I agree to the '),
              GestureDetector(
                onTap: () => _openLegal('privacy.html'),
                child: const Text('Privacy Policy', style: TextStyle(color: Colors.blue)),
              ),
            ],
          ),
          controlAffinity: ListTileControlAffinity.leading,
          contentPadding: EdgeInsets.zero,
        ),
      ],
    );
  }

  Widget _loadingOrText(bool loading, String text) {
    if (loading) {
      return const SizedBox(
        width: 20,
        height: 20,
        child: CircularProgressIndicator(strokeWidth: 2),
      );
    }
    return Text(text);
  }
}

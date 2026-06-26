import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:in_app_purchase/in_app_purchase.dart';
import 'package:provider/provider.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../config/api_config.dart';
import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../core/subscription_service.dart';
import '../../models/models.dart';

class SubscriptionScreen extends StatefulWidget {
  const SubscriptionScreen({super.key});

  @override
  State<SubscriptionScreen> createState() => _SubscriptionScreenState();
}

class _SubscriptionScreenState extends State<SubscriptionScreen> {
  final _store = SubscriptionService.instance;
  EntitlementsInfo? _entitlements;
  String? _message;

  @override
  void initState() {
    super.initState();
    _bootstrap();
  }

  Future<void> _bootstrap() async {
    final token = context.read<AuthSession>().token;
    _store.authToken = token;
    await _store.init();
    await _loadEntitlements();
  }

  Future<void> _loadEntitlements() async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    try {
      final status = await ApiClient.instance.getSubscription(token);
      if (mounted) setState(() => _entitlements = status.entitlements);
    } on ApiException catch (e) {
      if (mounted) setState(() => _message = e.message);
    }
  }

  Future<void> _purchase(ProductDetails product) async {
    _store.authToken = context.read<AuthSession>().token;
    await _store.purchase(product);
    await _refreshFromStore();
  }

  Future<void> _restore() async {
    _store.authToken = context.read<AuthSession>().token;
    await _store.restore();
    await _refreshFromStore();
  }

  Future<void> _refreshFromStore() async {
    await _loadEntitlements();
    if (!mounted) return;
    setState(() {
      _message = _store.successMessage ?? _store.errorMessage;
    });
  }

  Future<void> _grantDev() async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    try {
      final ent = await ApiClient.instance.verifyDevSubscription(token);
      if (mounted) {
        setState(() {
          _entitlements = ent;
          _message = 'Dev membership activated';
        });
      }
    } on ApiException catch (e) {
      setState(() => _message = e.message);
    }
  }

  Future<void> _openLegal(String path) async {
    await launchUrl(Uri.parse(ApiConfig.legalUrl(path)), mode: LaunchMode.externalApplication);
  }

  @override
  Widget build(BuildContext context) {
    final e = _entitlements;
    return ListenableBuilder(
      listenable: _store,
      builder: (context, _) {
        return Scaffold(
          appBar: AppBar(title: const Text('Membership')),
          body: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              const Text('Current plan', style: TextStyle(fontWeight: FontWeight.bold)),
              if (e == null)
                const Padding(padding: EdgeInsets.all(16), child: CircularProgressIndicator())
              else ...[
                ListTile(title: const Text('Member'), trailing: Text(e.isMember ? 'Yes' : 'No')),
                ListTile(title: const Text('Friends'), trailing: Text('${e.maxFriends}')),
                ListTile(
                  title: const Text('Geofences'),
                  trailing: Text(e.maxGeofences >= 999 ? 'Unlimited' : '${e.maxGeofences}'),
                ),
              ],
              const Divider(),
              const Text('Subscribe', style: TextStyle(fontWeight: FontWeight.bold)),
              if (_store.isLoading && _store.products.isEmpty)
                const Padding(padding: EdgeInsets.all(16), child: CircularProgressIndicator())
              else if (_store.products.isEmpty)
                const Text('No products loaded. Check store configuration.')
              else
                ..._store.products.map(
                  (p) => ListTile(
                    title: Text(p.title),
                    subtitle: Text(p.description),
                    trailing: FilledButton(
                      onPressed: _store.isPurchasing ? null : () => _purchase(p),
                      child: Text(p.price),
                    ),
                  ),
                ),
              const SizedBox(height: 8),
              OutlinedButton(
                onPressed: _store.isPurchasing ? null : _restore,
                child: _store.isPurchasing
                    ? const SizedBox(
                        width: 18,
                        height: 18,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Text('Restore purchases'),
              ),
              if (kDebugMode)
                FilledButton(onPressed: _grantDev, child: const Text('Dev: activate yearly')),
              const Divider(),
              ListTile(
                title: const Text('Subscription terms'),
                trailing: const Icon(Icons.open_in_new),
                onTap: () => _openLegal('subscription.html'),
              ),
              ListTile(
                title: const Text('Privacy policy'),
                trailing: const Icon(Icons.open_in_new),
                onTap: () => _openLegal('privacy.html'),
              ),
              if (_message != null)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Text(_message!, style: Theme.of(context).textTheme.bodySmall),
                ),
            ],
          ),
        );
      },
    );
  }
}

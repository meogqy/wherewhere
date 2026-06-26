import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../core/location_service.dart';
import '../../models/models.dart';

class GeofenceListScreen extends StatefulWidget {
  const GeofenceListScreen({super.key});

  @override
  State<GeofenceListScreen> createState() => _GeofenceListScreenState();
}

class _GeofenceListScreenState extends State<GeofenceListScreen> {
  List<GeofenceItem> _geofences = [];
  String? _error;
  final _nameCtrl = TextEditingController(text: 'Home');

  @override
  void dispose() {
    _nameCtrl.dispose();
    super.dispose();
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    try {
      final list = await ApiClient.instance.listGeofences(token);
      if (mounted) setState(() => _geofences = list);
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.message);
    }
  }

  Future<void> _create() async {
    final token = context.read<AuthSession>().token;
    final pos = context.read<LocationService>().lastPosition;
    if (token == null || pos == null) {
      setState(() => _error = 'Cannot get current location');
      return;
    }
    try {
      await ApiClient.instance.createGeofence(
        token,
        name: _nameCtrl.text.trim().isEmpty ? 'Home' : _nameCtrl.text.trim(),
        lat: pos.latitude,
        lng: pos.longitude,
      );
      await _load();
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    }
  }

  Future<void> _delete(GeofenceItem g) async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;
    await ApiClient.instance.deleteGeofence(token, g.id);
    await _load();
  }

  Future<void> _edit(GeofenceItem g) async {
    final nameCtrl = TextEditingController(text: g.name);
    var radius = g.radiusM.toDouble();
    var notifyEnter = g.notifyEnter;
    var notifyExit = g.notifyExit;

    final saved = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          title: const Text('Edit geofence'),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextField(
                  controller: nameCtrl,
                  decoration: const InputDecoration(labelText: 'Name'),
                ),
                const SizedBox(height: 12),
                Text('Radius: ${radius.round()} m'),
                Slider(
                  value: radius,
                  min: 50,
                  max: 1000,
                  divisions: 19,
                  label: '${radius.round()} m',
                  onChanged: (v) => setDialogState(() => radius = v),
                ),
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: const Text('Notify on enter'),
                  value: notifyEnter,
                  onChanged: (v) => setDialogState(() => notifyEnter = v),
                ),
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: const Text('Notify on exit'),
                  value: notifyExit,
                  onChanged: (v) => setDialogState(() => notifyExit = v),
                ),
              ],
            ),
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
            FilledButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('Save')),
          ],
        ),
      ),
    );

    final name = nameCtrl.text.trim().isEmpty ? g.name : nameCtrl.text.trim();
    nameCtrl.dispose();

    if (saved != true || !mounted) return;

    final token = context.read<AuthSession>().token;
    if (token == null) return;
    try {
      await ApiClient.instance.updateGeofence(
        token,
        g.id,
        name: name,
        radiusM: radius.round(),
        notifyEnter: notifyEnter,
        notifyExit: notifyExit,
      );
      await _load();
    } on ApiException catch (e) {
      setState(() => _error = e.message);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Geofences')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            controller: _nameCtrl,
            decoration: const InputDecoration(labelText: 'Name', border: OutlineInputBorder()),
          ),
          const SizedBox(height: 8),
          FilledButton(onPressed: _create, child: const Text('Create at current location')),
          const SizedBox(height: 24),
          const Text('My geofences', style: TextStyle(fontWeight: FontWeight.bold)),
          if (_geofences.isEmpty)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 8),
              child: Text('No geofences yet. Free plan allows 1.'),
            ),
          ..._geofences.map(
            (g) => ListTile(
              title: Text(g.name),
              subtitle: Text(
                '${g.lat.toStringAsFixed(4)}, ${g.lng.toStringAsFixed(4)} · '
                '${g.radiusM}m · ${g.lastState}\n'
                'Enter: ${g.notifyEnter ? 'on' : 'off'} · Exit: ${g.notifyExit ? 'on' : 'off'}',
              ),
              isThreeLine: true,
              onTap: () => _edit(g),
              trailing: IconButton(
                icon: const Icon(Icons.delete_outline),
                onPressed: () => _delete(g),
              ),
            ),
          ),
          if (_error != null) Text(_error!, style: const TextStyle(color: Colors.red)),
        ],
      ),
    );
  }
}

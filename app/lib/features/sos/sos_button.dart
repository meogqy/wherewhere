import 'dart:async';

import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../core/location_service.dart';

class SosButton extends StatefulWidget {
  const SosButton({super.key});

  @override
  State<SosButton> createState() => _SosButtonState();
}

class _SosButtonState extends State<SosButton> {
  bool _pressing = false;
  int _countdown = 3;
  bool _sent = false;
  String? _activeAlertId;
  String? _error;
  Timer? _timer;

  void _beginPress() {
    if (_sent) return;
    setState(() {
      _pressing = true;
      _countdown = 3;
      _error = null;
    });
    _timer?.cancel();
    var remaining = 3;
    _timer = Timer.periodic(const Duration(seconds: 1), (t) async {
      if (!_pressing) {
        t.cancel();
        return;
      }
      remaining -= 1;
      if (mounted) setState(() => _countdown = remaining);
      if (remaining <= 0) {
        t.cancel();
        await _send();
      }
    });
  }

  void _cancelPress() {
    if (_countdown > 0) {
      _timer?.cancel();
      setState(() => _pressing = false);
    }
  }

  Future<void> _send() async {
    final token = context.read<AuthSession>().token;
    final pos = context.read<LocationService>().lastPosition;
    if (token == null || pos == null) {
      setState(() {
        _error = 'Cannot get location';
        _pressing = false;
      });
      return;
    }
    try {
      final alert = await ApiClient.instance.triggerSos(
        token,
        lat: pos.latitude,
        lng: pos.longitude,
      );
      if (mounted) {
        setState(() {
          _sent = true;
          _pressing = false;
          _activeAlertId = alert.id;
        });
      }
    } on ApiException catch (e) {
      if (mounted) {
        setState(() {
          _error = e.message;
          _pressing = false;
        });
      }
    }
  }

  Future<void> _resolve() async {
    final token = context.read<AuthSession>().token;
    final alertId = _activeAlertId;
    if (token == null || alertId == null) return;
    try {
      await ApiClient.instance.resolveSos(token, alertId);
      if (mounted) {
        setState(() {
          _sent = false;
          _activeAlertId = null;
          _error = null;
        });
      }
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.message);
    }
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (_sent)
          Column(
            children: [
              const Text('Friends notified', style: TextStyle(color: Colors.green, fontSize: 12)),
              TextButton(
                onPressed: _resolve,
                style: TextButton.styleFrom(
                  foregroundColor: Colors.white,
                  backgroundColor: Colors.black54,
                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                  minimumSize: Size.zero,
                  tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                ),
                child: const Text('Cancel SOS', style: TextStyle(fontSize: 11)),
              ),
            ],
          )
        else if (_pressing)
          Text('Release to cancel · $_countdown', style: const TextStyle(color: Colors.white, fontSize: 12)),
        GestureDetector(
          onTapDown: (_) => _beginPress(),
          onTapUp: (_) => _cancelPress(),
          onTapCancel: _cancelPress,
          child: Container(
            width: 56,
            height: 56,
            decoration: BoxDecoration(
              color: _sent ? Colors.grey : Colors.red,
              shape: BoxShape.circle,
            ),
            alignment: Alignment.center,
            child: Text(
              _sent ? 'SENT' : 'SOS',
              style: const TextStyle(color: Colors.white, fontWeight: FontWeight.bold, fontSize: 12),
            ),
          ),
        ),
        if (_error != null)
          Text(_error!, style: const TextStyle(color: Colors.red, fontSize: 10)),
      ],
    );
  }
}

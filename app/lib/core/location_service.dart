import 'dart:async';

import 'package:battery_plus/battery_plus.dart';
import 'package:flutter/foundation.dart';
import 'package:geolocator/geolocator.dart';

import 'api_client.dart';

class LocationService extends ChangeNotifier {
  Position? _lastPosition;
  Timer? _uploadTimer;
  StreamSubscription<Position>? _positionSub;
  int uploadCount = 0;
  LocationPermission? permission;

  Position? get lastPosition => _lastPosition;

  Future<void> requestPermission() async {
    final serviceEnabled = await Geolocator.isLocationServiceEnabled();
    if (!serviceEnabled) return;

    permission = await Geolocator.checkPermission();
    if (permission == LocationPermission.denied) {
      permission = await Geolocator.requestPermission();
    }
    if (permission == LocationPermission.deniedForever) return;

    permission = await Geolocator.requestPermission();
    notifyListeners();
  }

  Future<void> start(String token) async {
    await requestPermission();
    await _positionSub?.cancel();
    _positionSub = Geolocator.getPositionStream(
      locationSettings: const LocationSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 50,
      ),
    ).listen((pos) {
      _lastPosition = pos;
      notifyListeners();
    });

    _uploadTimer?.cancel();
    _uploadTimer = Timer.periodic(const Duration(seconds: 30), (_) {
      _uploadLatest(token);
    });
    await _uploadLatest(token);
  }

  void stop() {
    _uploadTimer?.cancel();
    _uploadTimer = null;
    _positionSub?.cancel();
    _positionSub = null;
  }

  Future<void> _uploadLatest(String token) async {
    final pos = _lastPosition;
    if (pos == null) return;

    final battery = Battery();
    final level = await battery.batteryLevel;

    try {
      await ApiClient.instance.uploadLocations(token, [
        {
          'lat': pos.latitude,
          'lng': pos.longitude,
          'accuracy_m': pos.accuracy,
          'battery_pct': level,
          'network_type': 'unknown',
          'recorded_at': DateTime.now().toUtc().toIso8601String(),
        },
      ]);
      uploadCount += 1;
      notifyListeners();
    } catch (_) {
      // retry on next tick
    }
  }

  @override
  void dispose() {
    stop();
    super.dispose();
  }
}

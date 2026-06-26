import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../models/models.dart';
import 'api_client.dart';

class AuthSession extends ChangeNotifier {
  AuthSession(this._storage);

  final FlutterSecureStorage _storage;
  static const _tokenKey = 'access_token';
  static const _userIdKey = 'user_id';
  static const _emailKey = 'email';
  static const _nicknameKey = 'nickname';

  String? _token;
  AuthUser? _user;
  bool _isLoading = false;
  String? _errorMessage;
  String? pendingInviteCode;

  String? get token => _token;
  AuthUser? get user => _user;
  bool get isLoggedIn => _token != null;
  bool get isLoading => _isLoading;
  String? get errorMessage => _errorMessage;

  Future<void> restore() async {
    _token = await _storage.read(key: _tokenKey);
    final userId = await _storage.read(key: _userIdKey);
    final email = await _storage.read(key: _emailKey);
    final nickname = await _storage.read(key: _nicknameKey);
    if (_token != null && userId != null && email != null && nickname != null) {
      _user = AuthUser(id: userId, email: email, nickname: nickname, isNew: false);
    }
    notifyListeners();
    if (_token != null) {
      await refreshProfile();
    }
  }

  Future<void> refreshProfile() async {
    final token = _token;
    if (token == null) return;
    try {
      final me = await ApiClient.instance.getMe(token);
      _user = me;
      await _storage.write(key: _userIdKey, value: me.id);
      await _storage.write(key: _emailKey, value: me.email);
      await _storage.write(key: _nicknameKey, value: me.nickname);
      notifyListeners();
    } catch (_) {
      // Keep cached profile if network fails.
    }
  }

  Future<void> login({required String email, required String password}) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();
    try {
      final resp = await ApiClient.instance.login(email: email, password: password);
      await _persist(resp);
    } on ApiException catch (e) {
      _errorMessage = _friendlyError(e);
    } catch (e) {
      _errorMessage = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<void> register({
    required String email,
    required String password,
    String nickname = '',
  }) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();
    try {
      final resp = await ApiClient.instance.register(
        email: email,
        password: password,
        nickname: nickname,
      );
      await _persist(resp);
    } on ApiException catch (e) {
      _errorMessage = _friendlyError(e);
    } catch (e) {
      _errorMessage = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<void> _persist(AuthResponse resp) async {
    _token = resp.accessToken;
    _user = resp.user;
    await _storage.write(key: _tokenKey, value: _token);
    await _storage.write(key: _userIdKey, value: _user!.id);
    await _storage.write(key: _emailKey, value: _user!.email);
    await _storage.write(key: _nicknameKey, value: _user!.nickname);
  }

  String _friendlyError(ApiException e) {
    switch (e.message) {
      case 'INVALID_CREDENTIALS':
        return 'Invalid email or password';
      case 'EMAIL_TAKEN':
        return 'This email is already registered';
      case 'INVALID_EMAIL':
        return 'Please enter a valid email';
      case 'WEAK_PASSWORD':
        return 'Password must be at least 8 characters with letters and numbers';
      default:
        return e.message;
    }
  }

  Future<void> logout() async {
    _token = null;
    _user = null;
    await _storage.deleteAll();
    notifyListeners();
  }
}

import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:in_app_purchase/in_app_purchase.dart';
import 'package:in_app_purchase_android/in_app_purchase_android.dart';

import 'api_client.dart';

class SubscriptionService extends ChangeNotifier {
  SubscriptionService._();
  static final SubscriptionService instance = SubscriptionService._();

  static const iosMonthly = 'app.wherewhere.ios.monthly';
  static const iosYearly = 'app.wherewhere.ios.yearly';
  static const androidMonthly = 'app.wherewhere.android.monthly';
  static const androidYearly = 'app.wherewhere.android.yearly';

  final InAppPurchase _iap = InAppPurchase.instance;

  List<ProductDetails> products = [];
  bool isLoading = false;
  bool isPurchasing = false;
  String? errorMessage;
  String? successMessage;

  StreamSubscription<List<PurchaseDetails>>? _purchaseSub;
  bool _storeAvailable = false;
  String? authToken;

  static Set<String> get _productIds => Platform.isIOS
      ? {iosMonthly, iosYearly}
      : {androidMonthly, androidYearly};

  Future<void> init() async {
    _storeAvailable = await _iap.isAvailable();
    if (!_storeAvailable) {
      errorMessage = 'Store not available';
      notifyListeners();
      return;
    }
    _purchaseSub ??= _iap.purchaseStream.listen(
      _onPurchaseUpdate,
      onError: (Object e) {
        errorMessage = e.toString();
        isPurchasing = false;
        notifyListeners();
      },
    );
    await loadProducts();
  }

  Future<void> loadProducts() async {
    if (!_storeAvailable) return;
    isLoading = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _iap.queryProductDetails(_productIds);
      if (response.error != null) {
        errorMessage = response.error!.message;
      }
      products = response.productDetails.toList()
        ..sort((a, b) => a.rawPrice.compareTo(b.rawPrice));
    } catch (e) {
      errorMessage = e.toString();
    } finally {
      isLoading = false;
      notifyListeners();
    }
  }

  Future<void> purchase(ProductDetails product) async {
    if (!_storeAvailable || isPurchasing) return;
    isPurchasing = true;
    errorMessage = null;
    successMessage = null;
    notifyListeners();
    try {
      final param = PurchaseParam(productDetails: product);
      await _iap.buyNonConsumable(purchaseParam: param);
    } catch (e) {
      errorMessage = e.toString();
      isPurchasing = false;
      notifyListeners();
    }
  }

  Future<void> restore() async {
    if (!_storeAvailable) return;
    isPurchasing = true;
    errorMessage = null;
    successMessage = null;
    notifyListeners();
    try {
      await _iap.restorePurchases();
      successMessage = 'Restore requested';
    } catch (e) {
      errorMessage = e.toString();
    } finally {
      isPurchasing = false;
      notifyListeners();
    }
  }

  Future<void> _onPurchaseUpdate(List<PurchaseDetails> purchases) async {
    final token = authToken;
    if (token == null) return;

    for (final purchase in purchases) {
      if (purchase.status == PurchaseStatus.pending) {
        continue;
      }
      if (purchase.status == PurchaseStatus.error) {
        errorMessage = purchase.error?.message ?? 'Purchase failed';
        isPurchasing = false;
        notifyListeners();
        continue;
      }
      if (purchase.status == PurchaseStatus.canceled) {
        isPurchasing = false;
        notifyListeners();
        continue;
      }

      if (purchase.status == PurchaseStatus.purchased ||
          purchase.status == PurchaseStatus.restored) {
        try {
          await _syncWithBackend(token, purchase);
          successMessage = 'Subscription active';
          errorMessage = null;
        } on ApiException catch (e) {
          errorMessage = e.message;
        } catch (e) {
          errorMessage = e.toString();
        }
      }

      if (purchase.pendingCompletePurchase) {
        await _iap.completePurchase(purchase);
      }
      isPurchasing = false;
      notifyListeners();
    }
  }

  Future<void> _syncWithBackend(String authToken, PurchaseDetails purchase) async {
    if (Platform.isAndroid && purchase is GooglePlayPurchaseDetails) {
      final playPurchase = purchase.billingClientPurchase;
      await ApiClient.instance.verifyPlayPurchase(
        authToken,
        productId: purchase.productID,
        purchaseToken: playPurchase.purchaseToken,
      );
      return;
    }

    final jws = purchase.verificationData.serverVerificationData;
    if (jws.isEmpty) {
      throw ApiException('Missing transaction verification data');
    }
    await ApiClient.instance.verifyIOSPurchase(
      authToken,
      transactionJws: jws,
    );
  }

  void disposeService() {
    _purchaseSub?.cancel();
    _purchaseSub = null;
  }
}

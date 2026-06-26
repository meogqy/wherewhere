import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:intl/intl.dart';

import '../../core/api_client.dart';
import '../../core/auth_session.dart';
import '../../models/models.dart';

class NotificationsScreen extends StatefulWidget {
  const NotificationsScreen({super.key});

  @override
  State<NotificationsScreen> createState() => _NotificationsScreenState();
}

class _NotificationsScreenState extends State<NotificationsScreen> {
  List<NotificationItem> _items = [];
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
      final list = await ApiClient.instance.listNotifications(token);
      if (mounted) setState(() => _items = list);
    } on ApiException catch (e) {
      if (mounted) setState(() => _error = e.message);
    }
  }

  Future<void> _open(NotificationItem item) async {
    final token = context.read<AuthSession>().token;
    if (token == null) return;

    if (item.isUnread) {
      try {
        await ApiClient.instance.markNotificationRead(token, item.id);
        if (mounted) {
          setState(() {
            _items = _items.map((n) {
              if (n.id == item.id) {
                return NotificationItem(
                  id: n.id,
                  type: n.type,
                  title: n.title,
                  body: n.body,
                  createdAt: n.createdAt,
                  readAt: DateTime.now(),
                );
              }
              return n;
            }).toList();
          });
        }
      } on ApiException catch (e) {
        if (mounted) setState(() => _error = e.message);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final fmt = DateFormat('MM-dd HH:mm');
    return Scaffold(
      appBar: AppBar(title: const Text('Notifications')),
      body: RefreshIndicator(
        onRefresh: _load,
        child: _items.isEmpty && _error == null
            ? ListView(children: const [SizedBox(height: 120), Center(child: Text('No notifications'))])
            : ListView.builder(
                itemCount: _items.length,
                itemBuilder: (context, i) {
                  final n = _items[i];
                  return ListTile(
                    title: Text(
                      n.title,
                      style: TextStyle(
                        fontWeight: n.isUnread ? FontWeight.bold : FontWeight.normal,
                      ),
                    ),
                    subtitle: Text('${n.body}\n${fmt.format(n.createdAt.toLocal())}'),
                    isThreeLine: true,
                    leading: Icon(
                      n.isUnread ? Icons.mark_email_unread_outlined : Icons.mark_email_read_outlined,
                      color: n.isUnread ? Theme.of(context).colorScheme.primary : Colors.grey,
                    ),
                    onTap: () => _open(n),
                  );
                },
              ),
      ),
    );
  }
}

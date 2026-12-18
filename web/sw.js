// Só para o lembrete diário (Web Push): nada de cache aqui.
self.addEventListener('push', (ev) => {
  const msg = ev.data ? ev.data.json() : { title: 'Hábitos', body: 'Hora de marcar os hábitos de hoje.' };
  ev.waitUntil(self.registration.showNotification(msg.title, {
    body: msg.body, icon: 'assets/icons/icon-192.png', tag: 'lembrete',
  }));
});

self.addEventListener('notificationclick', (ev) => {
  ev.notification.close();
  ev.waitUntil((async () => {
    const open = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    if (open.length) return open[0].focus();
    return self.clients.openWindow('./');
  })());
});

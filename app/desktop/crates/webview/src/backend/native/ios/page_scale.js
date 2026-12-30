document.addEventListener('DOMContentLoaded', () => {
  const found = document.querySelector('meta[name="viewport"]');
  const scale = found || document.head.appendChild(document.createElement('meta'));
  scale.name = 'viewport';
  scale.content =
    'width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no, viewport-fit=cover';
});

const preview = async () => {
  const at = 'crowbar://local';
  const reports = [];
  const sink = document.body.appendChild(
    Object.assign(document.createElement('iframe'), { name: 'sink' }));
  for (const enctype of ['text/plain', 'application/x-www-form-urlencoded', 'multipart/form-data']) {
    const form = document.body.appendChild(document.createElement('form'));
    Object.assign(form, { method: 'post', enctype, target: 'sink', action: at + '/v1/framed/form' });
    const answered = new Promise((resolve) => sink.addEventListener('load', resolve, { once: true }));
    form.submit();
    await answered;
  }
  addEventListener('message', (event) => {
    reports.push(event.data);
    if (reports.length === 2) parent.postMessage(reports, '*');
  });
  ['page', 'block'].forEach((name) => {
    const inner = document.createElement('iframe');
    inner.onload = () => inner.contentWindow.postMessage('told by the preview', '*');
    inner.src = at + '/panes/ext/git/ui/' + name + '.html#source=' + encodeURIComponent('__SOURCE__');
    document.body.append(inner);
  });
};
frame.srcdoc = '<body><script>(' + preview + ')()<\/script>';

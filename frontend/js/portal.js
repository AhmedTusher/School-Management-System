document.querySelectorAll('input[type="password"]').forEach(input => {
  const wrapper = document.createElement('div');
  wrapper.className = 'password-field';
  input.before(wrapper);
  wrapper.append(input);

  const toggle = document.createElement('button');
  toggle.type = 'button';
  toggle.className = 'password-toggle';
  toggle.setAttribute('aria-controls', input.id);
  toggle.setAttribute('aria-pressed', 'false');
  toggle.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path class="eye-slash" d="m3 3 18 18"/></svg>';

  function updateLabel() {
    const visible = input.type === 'text';
    const bangla = document.documentElement.lang === 'bn';
    const label = bangla
      ? (visible ? 'পাসওয়ার্ড লুকান' : 'পাসওয়ার্ড দেখুন')
      : (visible ? 'Hide password' : 'Show password');
    toggle.setAttribute('aria-label', label);
    toggle.title = label;
    toggle.setAttribute('aria-pressed', String(visible));
  }

  toggle.addEventListener('click', () => {
    input.type = input.type === 'password' ? 'text' : 'password';
    updateLabel();
  });
  document.addEventListener('schoollanguagechange', updateLabel);
  wrapper.append(toggle);
  updateLabel();
});

const studentClass = document.getElementById('class');
const studentGroup = document.getElementById('student-group');
const groupField = document.getElementById('student-group-field');
if (studentClass && studentGroup && groupField) {
  function updateStudentGroup() {
    const needsGroup = ['9', '10'].includes(studentClass.value);
    groupField.hidden = !needsGroup;
    studentGroup.required = needsGroup;
    studentGroup.disabled = !needsGroup;
    if (!needsGroup) studentGroup.value = '';
  }
  studentClass.addEventListener('change', updateStudentGroup);
  updateStudentGroup();
}

// Add student form: show the Student ID and login email that will be created.
const idPreview = document.getElementById('student-id-preview');
if (idPreview && studentClass) {
  const yearInput = document.getElementById('admit-year');
  const rollInput = document.getElementById('roll');
  const previewID = document.getElementById('preview-id');
  const previewEmail = document.getElementById('preview-email');
  function updateIDPreview() {
    const year = String(yearInput.value || '').trim();
    const cls = studentClass.value;
    const roll = parseInt(rollInput.value, 10);
    if (!/^\d{4}$/.test(year) || !cls) {
      previewID.textContent = 'Choose a class and year';
      previewEmail.textContent = '—';
      return;
    }
    const prefix = year + '-' + cls.padStart(2, '0') + '-';
    if (roll >= 1 && roll <= 999) {
      const id = prefix + String(roll).padStart(3, '0');
      previewID.textContent = id;
      previewEmail.textContent = id.replace(/-/g, '') + '@smpilot.edu.bd';
    } else {
      previewID.textContent = prefix + '… (next free roll)';
      previewEmail.textContent = prefix.replace(/-/g, '') + '…@smpilot.edu.bd';
    }
  }
  [studentClass, yearInput, rollInput].forEach(el => {
    el.addEventListener('input', updateIDPreview);
    el.addEventListener('change', updateIDPreview);
  });
  updateIDPreview();
}

if (location.pathname === '/login' || location.pathname === '/admin/login') {
  document.querySelectorAll('.login-card input[name="email"], .login-card input[name="password"]').forEach(input => {
    input.value = '';
    input.readOnly = true;
    const unlock = () => { input.readOnly = false; };
    input.addEventListener('focus', unlock, { once: true });
    input.addEventListener('pointerdown', unlock, { once: true });
  });
}

window.copyTemporaryPassword = function(btn, elementId) {
  const el = document.getElementById(elementId);
  if (!el || !btn) return;
  const text = el.textContent.trim();
  const labelSpan = btn.querySelector('.copy-btn-label');
  const iconSpan = btn.querySelector('.copy-btn-icon');
  const origLabel = labelSpan ? labelSpan.textContent : 'Copy';

  function markCopied() {
    if (labelSpan) labelSpan.textContent = 'Copied! ✓';
    if (iconSpan) iconSpan.textContent = '✓';
    btn.classList.add('copied');
    setTimeout(() => {
      if (labelSpan) labelSpan.textContent = origLabel;
      if (iconSpan) iconSpan.textContent = '📋';
      btn.classList.remove('copied');
    }, 2500);
  }

  function fallbackCopy() {
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.focus();
    ta.select();
    try {
      document.execCommand('copy');
      markCopied();
    } catch (e) {
      alert('Temporary password: ' + text);
    }
    document.body.removeChild(ta);
  }

  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(text).then(markCopied).catch(fallbackCopy);
  } else {
    fallbackCopy();
  }
};

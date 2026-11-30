// progress.js - read-only Student Progress for teachers (/admin?tab=progress).
// Fetches GET /api/teacher/students/<id>/progress?subject=... and draws it with Chart.js.
(function () {
  'use strict';
  var classSel = document.getElementById('pg_class');
  if (!classSel) return;
  var studentSel = document.getElementById('pg_student');
  var subjectSel = document.getElementById('pg_subject');
  var viewBtn = document.getElementById('pg_view');
  var result = document.getElementById('pg_result');
  var statusBox = document.getElementById('pg_status');
  var body = document.getElementById('pg_body');
  var cardsBox = document.getElementById('pg_cards');
  var titleEl = document.getElementById('pg_title');
  var table = document.getElementById('pg_table');
  var chart = null;
  var controller = null;
  var COLORS = ['#2563eb', '#16a34a', '#d97706', '#9333ea', '#dc2626', '#0891b2', '#be185d', '#65a30d', '#7c3aed', '#ea580c', '#0d9488', '#4b5563'];

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text !== undefined) n.textContent = text;
    return n;
  }
  function fmt(n) { return n === null || n === undefined ? '—' : String(n); }
  function signed(n) { return (n > 0 ? '+' : '') + n; }

  function showStatus(kind, message) {
    result.hidden = false;
    body.hidden = true;
    statusBox.className = 'progress-status progress-' + kind;
    statusBox.textContent = message;
    statusBox.hidden = false;
  }

  // Student dropdown only lists students of the chosen class (options are rebuilt,
  // because some browsers ignore "hidden" on <option>).
  var allStudentOptions = Array.prototype.slice.call(studentSel.options, 1);
  function filterStudents() {
    var cls = classSel.value;
    while (studentSel.options.length > 1) studentSel.remove(1);
    allStudentOptions.forEach(function (o) {
      if (o.getAttribute('data-class') === cls) { o.hidden = false; studentSel.appendChild(o); }
    });
    studentSel.value = '';
    studentSel.disabled = !cls;
    resetSubjects([]);
    viewBtn.disabled = true;
    result.hidden = true;
  }

  function resetSubjects(names) {
    subjectSel.innerHTML = '';
    var all = el('option', '', 'All Subjects');
    all.value = '';
    subjectSel.appendChild(all);
    names.forEach(function (n) {
      var o = el('option', '', n);
      o.value = n;
      subjectSel.appendChild(o);
    });
  }

  function load(subject, fillSubjects) {
    var id = studentSel.value;
    if (!id) return;
    if (controller) controller.abort();
    controller = new AbortController();
    var url = '/api/teacher/students/' + encodeURIComponent(id) + '/progress';
    if (subject) url += '?subject=' + encodeURIComponent(subject);
    showStatus('loading', 'Loading progress…');
    viewBtn.disabled = true;
    fetch(url, { credentials: 'same-origin', signal: controller.signal, headers: { Accept: 'application/json' } })
      .then(function (res) {
        return res.json().catch(function () { return {}; }).then(function (data) {
          if (!res.ok) throw new Error(data.error || 'Could not load progress (error ' + res.status + ').');
          return data;
        });
      })
      .then(function (data) {
        viewBtn.disabled = false;
        if (fillSubjects) {
          resetSubjects((data.series || []).map(function (s) { return s.name; }));
        }
        render(data);
      })
      .catch(function (err) {
        if (err.name === 'AbortError') return;
        viewBtn.disabled = false;
        showStatus('error', err.message || 'Something went wrong. Please try again.');
      });
  }

  function card(label, value, extra) {
    var c = el('div', 'progress-card');
    c.appendChild(el('span', 'progress-card-label', label));
    var v = el('strong', 'progress-card-value' + (extra ? ' ' + extra : ''), value);
    c.appendChild(v);
    return c;
  }

  function render(data) {
    var hasData = data.exams && data.exams.length > 0 && data.series && data.series.length > 0;
    if (!hasData) {
      if (chart) { chart.destroy(); chart = null; }
      showStatus('empty', 'No published results yet for this student' + (data.subject ? ' in ' + data.subject : '') + '.');
      return;
    }
    result.hidden = false;
    statusBox.hidden = true;
    body.hidden = false;

    // Summary cards
    var s = data.summary || {};
    cardsBox.innerHTML = '';
    cardsBox.appendChild(card('Latest overall %', s.latestOverall === null || s.latestOverall === undefined ? '—' : s.latestOverall + '%' + (s.latestExam ? ' · ' + s.latestExam : '')));
    cardsBox.appendChild(card('Best subject', s.bestSubject || '—'));
    cardsBox.appendChild(card('Weakest subject', s.weakestSubject || '—'));
    var trendClass = s.trend === 'Improving' ? 'trend-up' : s.trend === 'Declining' ? 'trend-down' : '';
    var arrow = s.trend === 'Improving' ? '▲ ' : s.trend === 'Declining' ? '▼ ' : s.trend === 'Steady' ? '► ' : '';
    cardsBox.appendChild(card('Trend (last 3 exams)', arrow + (s.trend || '—'), trendClass));
    cardsBox.appendChild(card('Attendance', s.attendance === null || s.attendance === undefined ? 'Not available' : s.attendance + '%'));

    titleEl.textContent = data.student.name + ' · Class ' + data.student.class + ' · ' + (data.subject || 'All Subjects');

    // Chart datasets
    var datasets = [];
    data.series.forEach(function (ser, i) {
      var color = COLORS[i % COLORS.length];
      datasets.push({
        label: ser.name, data: ser.points.map(function (p) { return p.marks; }), meta: ser.points,
        borderColor: color, backgroundColor: color, borderWidth: 2, tension: 0.25, pointRadius: 4, pointHoverRadius: 6, spanGaps: true
      });
    });
    if (data.overall) {
      datasets.push({
        label: 'Overall average', data: data.overall.points.map(function (p) { return p.marks; }), meta: data.overall.points,
        borderColor: '#142747', backgroundColor: '#142747', borderWidth: 4, borderDash: [8, 5], tension: 0.25, pointRadius: 5, pointHoverRadius: 7, spanGaps: true
      });
    } else {
      datasets.push({
        label: 'Class average', data: data.classAverage.map(function (p) { return p.average; }), meta: null,
        borderColor: '#f59e0b', backgroundColor: '#f59e0b', borderWidth: 2, borderDash: [6, 4], tension: 0.25, pointRadius: 3, spanGaps: true
      });
    }
    if (chart) chart.destroy();
    chart = new Chart(document.getElementById('pg_chart'), {
      type: 'line',
      data: { labels: data.exams, datasets: datasets },
      options: {
        responsive: true, maintainAspectRatio: false,
        interaction: { mode: 'nearest', intersect: true },
        scales: {
          y: { min: 0, max: 100, title: { display: true, text: 'Marks (%)' } },
          x: { title: { display: true, text: 'Examination' } }
        },
        plugins: {
          legend: { position: 'bottom' },
          tooltip: {
            callbacks: {
              title: function (items) { return items[0].label; },
              label: function (ctx) {
                var ds = ctx.dataset;
                if (ctx.parsed.y === null || ctx.parsed.y === undefined) return ds.label + ': no result';
                if (!ds.meta) return ds.label + ': ' + ctx.parsed.y;
                var p = ds.meta[ctx.dataIndex];
                var line = ds.label + ': ' + p.marks + ' (Grade ' + p.grade + ')';
                if (p.change !== null && p.change !== undefined) line += ' · ' + signed(p.change) + ' vs previous';
                return line;
              }
            }
          }
        }
      }
    });

    // Table of exact marks
    table.innerHTML = '';
    var thead = el('thead'), hr = el('tr');
    hr.appendChild(el('th', '', 'Subject'));
    data.exams.forEach(function (e) { hr.appendChild(el('th', '', e)); });
    thead.appendChild(hr);
    table.appendChild(thead);
    var tbody = el('tbody');
    function row(name, points, bold) {
      var tr = el('tr');
      tr.appendChild(el('td', '', name)).style.fontWeight = bold ? '700' : '600';
      points.forEach(function (p) {
        var txt = p.marks === null || p.marks === undefined ? '—' : p.marks + (p.grade ? ' (' + p.grade + ')' : '');
        var td = el('td', '', txt);
        if (bold) td.style.fontWeight = '700';
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    }
    data.series.forEach(function (ser) { row(ser.name, ser.points, false); });
    if (data.overall) row('Overall average', data.overall.points, true);
    row('Class average', data.classAverage.map(function (c) { return { marks: c.average, grade: '' }; }), false);
    table.appendChild(tbody);
  }

  classSel.addEventListener('change', filterStudents);
  studentSel.addEventListener('change', function () {
    viewBtn.disabled = !studentSel.value;
    resetSubjects([]);
    if (studentSel.value) load('', true);
    else result.hidden = true;
  });
  document.getElementById('progressForm').addEventListener('submit', function (e) {
    e.preventDefault();
    load(subjectSel.value, false);
  });
})();

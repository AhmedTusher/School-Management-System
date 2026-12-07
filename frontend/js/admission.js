/*
 * admission.js
 * Live seat vacancy checks, class requirement rules, local draft backups,
 * file validation, and online admission submission (/api/admissions)
 */

// ----------------------------------------------------------------
// Default seat availability & per-class admission rules
// ----------------------------------------------------------------

// Fallback seat counts used before /api/admissions/seats responds
// 0 = no seats; null = not confirmed
const CLASS_9_GROUP_SEATS = {
  science: 5,
  humanities: 3,
  business: 0
};

const CLASS_SEAT_AVAILABILITY = {
  2: 18,
  3: 12,
  4: 0,
  5: 9,
  6: 40,
  7: 15,
  8: 0,
  9: Object.values(CLASS_9_GROUP_SEATS).reduce((sum, seats) => sum + seats, 0),
  10: 5
};

const ADMISSION_DATES = {
  open: '15 Nov 2026',
  deadline: '15 Dec 2026',
  exam: '22 Dec 2026',
  results: '28 Dec 2026',
  classes: '01 Jan 2027'
};

const ADMISSION_FILES = {
  policy: 'downloads/admission-policy-2027.pdf',
  prospectus: 'downloads/admission-prospectus.html',
  form: 'downloads/application-form.html'
};

/*
 * canStartApplication checks whether a class (and Class 9 group) currently accepts online applications
 */
function canStartApplication(value, group = "") {

  const rules = getAdmissionRequirements(value);

  if (Number(value) === 9) {
    return Object.hasOwn(CLASS_9_GROUP_SEATS, group) && CLASS_9_GROUP_SEATS[group] > 0;
  }

  return rules.valid &&
    Number(value) !== 10 &&
    (Number(value) === 1 || Number.isInteger(CLASS_SEAT_AVAILABILITY[Number(value)]) && CLASS_SEAT_AVAILABILITY[Number(value)] > 0);
}

/*
 * getAdmissionRequirements returns exam and document requirements for a chosen class
 */
function getAdmissionRequirements(value) {

  const classNumber = Number(value);
  const valid = Number.isInteger(classNumber) && classNumber >= 1 && classNumber <= 10;

  return {
    valid,
    needsAcademicCertificate: valid && classNumber >= 2 && classNumber <= 9,
    needsExam: valid && classNumber >= 2 && classNumber <= 9,
    selection: !valid
      ? null
      : classNumber === 1
        ? 'lottery'
        : classNumber <= 9
          ? 'written-exam'
          : 'school-notice'
  };
}

// ----------------------------------------------------------------
// Bilingual page setup, seat table updates & application form flow
// ----------------------------------------------------------------

(() => {

  let language = document.documentElement.lang === 'bn' ? 'bn' : 'en';
  const translate = (en, bn) => language === 'bn' ? bn : en;

  document.addEventListener('schoollanguagechange', event => {
    language = event.detail;
    renderSeatInformation();

    if (document.getElementById('applicationForm')) {
      updateClassRequirements();
    }
  });

  /*
   * renderSeatInformation updates live seat counters shown on the admission pages
   */
  function renderSeatInformation() {

    const class10Seats = CLASS_SEAT_AVAILABILITY[10];
    const vacancy = document.getElementById('class10Vacancy');

    if (vacancy) {
      vacancy.textContent = Number.isInteger(class10Seats) && class10Seats > 0
        ? translate(`${class10Seats} seats available in Class 10. Contact the school office for admission. There is no online application for Class 10.`, `১০ম শ্রেণিতে ${class10Seats}টি আসন খালি আছে। ভর্তির জন্য স্কুল অফিসে যোগাযোগ করুন। ১০ম শ্রেণির অনলাইন আবেদন নেই।`)
        : class10Seats === 0
          ? translate('No seats available in Class 10. Admission cannot proceed.', '১০ম শ্রেণিতে খালি আসন নেই। ভর্তি করা যাবে না।')
          : translate('Class 10 vacancy information is not confirmed. Contact the school office.', '১০ম শ্রেণির আসনসংখ্যা নিশ্চিত নয়। স্কুল অফিসে যোগাযোগ করুন।');
    }

    document.querySelectorAll('[data-seat-class]').forEach(node => {
      const value = CLASS_SEAT_AVAILABILITY[Number(node.dataset.seatClass)];

      node.textContent = Number.isInteger(value) && value > 0
        ? translate(`${value} seats`, `${value}টি আসন`)
        : value === 0
          ? translate('No seats', 'খালি নেই')
          : translate('Not confirmed', 'নিশ্চিত নয়');
    });

    document.querySelectorAll('[data-admission-date]').forEach(node => {
      const val = ADMISSION_DATES[node.dataset.admissionDate];
      if (val) {
        node.textContent = val;
      }
    });

    // An empty file path means the school office deleted that document: hide its button.
    let shownFiles = 0;
    document.querySelectorAll('[data-admission-file]').forEach(node => {
      const val = ADMISSION_FILES[node.dataset.admissionFile];
      node.hidden = val === '';
      if (val) {
        node.setAttribute('href', val);
      }
      if (!node.hidden) shownFiles++;
    });
    const noFiles = document.getElementById('admissionFilesEmpty');
    if (noFiles) {
      noFiles.hidden = shownFiles > 0;
    }
  }

  renderSeatInformation();

  const baseApiURL = location.protocol === 'file:'
    ? 'http://localhost:8080'
    : '';

  // Load current seat availability, dates, and files from the backend API
  fetch(baseApiURL + '/api/admissions/seats', { cache: 'no-store' })
    .then(r => (r.ok ? r.json() : null))
    .then(cfg => {
      if (!cfg || typeof cfg !== 'object') return;

      if (cfg.groups && typeof cfg.groups === 'object') {
        Object.entries(cfg.groups).forEach(([k, v]) => {
          if (Number.isInteger(v)) {
            CLASS_9_GROUP_SEATS[k] = v;
          }
        });
      }

      if (cfg.classes && typeof cfg.classes === 'object') {
        Object.entries(cfg.classes).forEach(([k, v]) => {
          if (Number.isInteger(v)) {
            CLASS_SEAT_AVAILABILITY[Number(k)] = v;
          }
        });
      }

      if (cfg.dates && typeof cfg.dates === 'object') {
        Object.entries(cfg.dates).forEach(([k, v]) => {
          if (typeof v === 'string' && v.trim()) {
            ADMISSION_DATES[k] = v.trim();
          }
        });
      }

      if (cfg.files && typeof cfg.files === 'object') {
        Object.entries(cfg.files).forEach(([k, v]) => {
          if (typeof v === 'string') {
            ADMISSION_FILES[k] = v.trim();
          }
        });
      }

      renderSeatInformation();

      if (document.getElementById('applicationForm')) {
        updateClassRequirements();
      }
    })
    .catch(() => {});

  if (!document.getElementById('applicationForm')) return;

  // ----------------------------------------------------------------
  // Form controls, file validation, and submission handlers
  // ----------------------------------------------------------------

  const storageKey = 'school-admission-drafts-v1';

  function readDrafts() {
    const data = JSON.parse(localStorage.getItem(storageKey) || '{}');

    if (!data || typeof data !== 'object' || Array.isArray(data)) {
      throw new Error('Invalid storage');
    }

    return data;
  }

  const application = document.getElementById('applicationForm');
  const photoInput = document.getElementById('studentPhoto');
  const photoPreview = document.getElementById('studentPhotoPreview');
  const photoError = document.getElementById('photoError');

  let photoUrl = null;

  function clearPhotoPreview() {
    if (photoUrl) {
      URL.revokeObjectURL(photoUrl);
    }

    photoUrl = null;
    photoPreview.removeAttribute('src');
    photoPreview.hidden = true;
  }

  // Validate student portrait upload and show preview
  photoInput.addEventListener('change', () => {
    clearPhotoPreview();
    photoInput.setCustomValidity('');
    photoError.textContent = '';

    const file = photoInput.files[0];
    if (!file) return;

    if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 5 * 1024 * 1024) {
      const error = translate('Choose a JPG, PNG or WebP photo no larger than 5 MB.', 'সর্বোচ্চ ৫ মেগাবাইটের JPG, PNG বা WebP ছবি দিন।');

      photoInput.setCustomValidity(error);
      photoError.textContent = error;
      photoInput.reportValidity();
      return;
    }

    photoUrl = URL.createObjectURL(file);
    photoPreview.src = photoUrl;
    photoPreview.hidden = false;
  });

  photoPreview.addEventListener('error', () => {
    clearPhotoPreview();
    const error = translate('This photo could not be opened. Choose another image.', 'ছবিটি খোলা যায়নি। অন্য ছবি দিন।');

    photoInput.setCustomValidity(error);
    photoError.textContent = error;
  });

  window.addEventListener('pagehide', event => {
    if (!event.persisted) {
      clearPhotoPreview();
    }
  });

  const certificateInputs = ['transferCertificate', 'academicCertificate'].map(id => document.getElementById(id));

  function validateCertificate(input) {
    input.setCustomValidity('');
    const error = document.getElementById(input.id + 'Error');
    error.textContent = '';

    if (input.matches(':disabled')) return true;

    const file = input.files[0];
    if (!file) return false;

    if (!['application/pdf', 'image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 5 * 1024 * 1024) {
      const text = translate('Choose a PDF, JPG, PNG or WebP file no larger than 5 MB.', 'সর্বোচ্চ ৫ মেগাবাইটের PDF, JPG, PNG বা WebP ফাইল দিন।');

      input.setCustomValidity(text);
      error.textContent = text;
      return false;
    }

    return true;
  }

  certificateInputs.forEach(input => input.addEventListener('change', () => validateCertificate(input)));

  document.getElementById('printApplication').addEventListener('click', () => {
    if (canStartApplication(application.elements.class.value, application.elements.group.value)) {
      window.print();
    }
  });

  const message = document.getElementById('applicationMessage');
  const classSelect = application.elements.class;
  const groupSelect = application.elements.group;
  const groupField = document.getElementById('class9GroupField');
  const academicFields = document.getElementById('academicFields');

  /*
   * updateClassRequirements toggles Class 9 groups, seat status text, and document sections
   */
  function updateClassRequirements() {

    const rules = getAdmissionRequirements(classSelect.value);
    const isClass9 = Number(classSelect.value) === 9;

    groupField.hidden = !isClass9;
    groupSelect.disabled = !isClass9;
    groupSelect.required = isClass9;

    if (!isClass9) {
      groupSelect.value = '';
    }

    const groupNames = {
      science: ['Science', 'বিজ্ঞান'],
      humanities: ['Humanities', 'মানবিক'],
      business: ['Business Studies', 'ব্যবসায় শিক্ষা']
    };

    Object.entries(CLASS_9_GROUP_SEATS).forEach(([key, seats]) => {
      const option = groupSelect.querySelector(`option[value="${key}"]`);
      option.textContent = translate(`${groupNames[key][0]} — ${seats} seats`, `${groupNames[key][1]} — ${seats.toLocaleString('bn-BD')}টি আসন`);
    });

    const allowed = canStartApplication(classSelect.value, groupSelect.value);
    const details = document.getElementById('applicationDetails');

    details.hidden = !allowed;
    details.disabled = !allowed;

    if (document.activeElement === classSelect || document.activeElement === groupSelect) {
      message.hidden = true;
    }

    const availability = isClass9
      ? CLASS_9_GROUP_SEATS[groupSelect.value]
      : CLASS_SEAT_AVAILABILITY[Number(classSelect.value)];

    const status = document.getElementById('seatAvailability');

    status.textContent = !rules.valid
      ? translate('Choose a class to continue.', 'এগিয়ে যেতে শ্রেণি নির্বাচন করুন।')
      : Number(classSelect.value) === 1
        ? translate('Class 1: continue to the lottery application form.', '১ম শ্রেণি: লটারির আবেদন পূরণ করুন।')
        : Number.isInteger(availability) && availability > 0
          ? Number(classSelect.value) === 10
            ? translate(`${availability} seats available. Contact the school office for Class 10 admission; no online application is offered.`, `${availability}টি আসন খালি আছে। ১০ম শ্রেণিতে ভর্তির জন্য স্কুল অফিসে যোগাযোগ করুন; অনলাইন আবেদন নেই।`)
            : translate(`${availability} seats available — you may continue.`, `${availability}টি আসন খালি আছে — আবেদন পূরণ করতে পারেন।`)
          : availability === 0
            ? translate('No seats available in this class. Applications cannot proceed.', 'এই শ্রেণিতে খালি আসন নেই। আবেদন করা যাবে না।')
            : translate('Seat availability is not confirmed. Contact the school office before applying.', 'খালি আসন নিশ্চিত করা হয়নি। আবেদনের আগে স্কুল অফিসে যোগাযোগ করুন।');

    if (isClass9) {
      const names = groupNames[groupSelect.value];

      status.textContent = !names
        ? translate('Choose a Class 9 group to check seats and continue.', 'আসন যাচাই ও আবেদন করতে নবম শ্রেণির বিভাগ নির্বাচন করুন।')
        : availability > 0
          ? translate(`${names[0]}: ${availability} seats available — you may continue.`, `${names[1]}: ${availability.toLocaleString('bn-BD')}টি আসন খালি আছে — আবেদন করতে পারেন।`)
          : translate(`No seats available in ${names[0]}. Applications cannot proceed for this group.`, `${names[1]} বিভাগে খালি আসন নেই। এই বিভাগে আবেদন করা যাবে না।`);
    }

    status.dataset.available = String(allowed);

    academicFields.hidden = !rules.needsAcademicCertificate;
    academicFields.disabled = !rules.needsAcademicCertificate;

    if (!rules.needsAcademicCertificate) {
      certificateInputs.forEach(input => {
        input.setCustomValidity('');
        document.getElementById(input.id + 'Error').textContent = '';
      });
    }

    const info = document.getElementById('classRequirements');

    info.textContent = !rules.valid
      ? translate('Choose a class to see its exam and document requirements.', 'পরীক্ষা ও কাগজপত্রের প্রয়োজনীয়তা দেখতে শ্রেণি নির্বাচন করুন।')
      : (rules.needsAcademicCertificate
        ? translate('Transfer certificate and previous academic certificate/report card are required, plus birth certificate, photographs and guardian details.', 'ছাড়পত্র, পূর্ববর্তী শিক্ষাগত সনদ/ফলাফল, জন্ম নিবন্ধন সনদ, ছবি ও অভিভাবকের তথ্য প্রয়োজন।')
        : translate('No previous academic certificate needed for Class 1. Prepare the birth certificate, photographs and guardian details.', '১ম শ্রেণিতে পূর্ববর্তী শিক্ষাগত সনদ প্রয়োজন নেই। জন্ম নিবন্ধন সনদ, ছবি ও অভিভাবকের তথ্য প্রস্তুত রাখুন।'))
        + ' ' + (rules.needsExam
          ? translate('Written admission exam: mandatory for Classes 2–9.', '২য়–৯ম শ্রেণির জন্য লিখিত ভর্তি পরীক্ষা বাধ্যতামূলক।')
          : rules.selection === 'lottery'
            ? translate('Selection: digital lottery; no admission exam for Class 1.', 'নির্বাচন: ডিজিটাল লটারি; ১ম শ্রেণিতে ভর্তি পরীক্ষা নেই।')
            : translate('Class 10: TC/e-TC transfer route, subject to a vacant seat, both schools’ approval and board permission.', '১০ম শ্রেণি: টিসি/ই-টিসির মাধ্যমে বদলি; খালি আসন, উভয় স্কুলের অনুমোদন ও বোর্ডের অনুমতি সাপেক্ষে।'));
  }

  classSelect.addEventListener('change', updateClassRequirements);
  groupSelect.addEventListener('change', updateClassRequirements);
  updateClassRequirements();

  const today = new Date();
  const dateString = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, '0')}-${String(today.getDate()).padStart(2, '0')}`;
  application.elements.dob.max = dateString;

  // Handle form submission, draft backup, and POST to backend
  application.addEventListener('submit', event => {

    event.preventDefault();

    if (!canStartApplication(classSelect.value, groupSelect.value)) {
      updateClassRequirements();
      document.getElementById('seatAvailability').scrollIntoView({ block: 'center' });
      return;
    }

    if (!certificateInputs.map(validateCertificate).every(Boolean)) {
      application.reportValidity();
      return;
    }

    const data = Object.fromEntries(
      [...new FormData(application)].map(([key, value]) => [key, value instanceof File ? value.name : value])
    );

    const dob = application.elements.dob;
    dob.setCustomValidity(data.dob >= dateString ? translate('Enter a birth date before today.', 'আজকের আগের জন্মতারিখ দিন।') : '');

    if (!application.reportValidity()) return;

    message.hidden = false;
    message.replaceChildren();

    try {
      const records = readDrafts();
      const bytes = crypto.getRandomValues(new Uint32Array(2));
      const reference = `DRAFT-${bytes[0].toString(16)}${bytes[1].toString(16)}`.toUpperCase();

      records[reference] = {
        ...data,
        savedAt: new Date().toISOString(),
        status: 'Local draft — not submitted'
      };

      localStorage.setItem(storageKey, JSON.stringify(records));

      const heading = document.createElement('h3');
      heading.textContent = translate('Application saved', 'আবেদন সংরক্ষিত');

      const text = document.createElement('p');
      text.textContent = translate(`Reference: ${reference}. Saved on this browser. Submitting to school office...`, `রেফারেন্স: ${reference}। ব্রাউজারে সংরক্ষিত এবং স্কুল অফিসে পাঠানো হচ্ছে...`);

      const download = document.createElement('button');
      download.type = 'button';
      download.textContent = translate('Download application copy', 'আবেদনের কপি ডাউনলোড');

      download.addEventListener('click', () => {
        const receipt = new Blob(
          [`ADMISSION APPLICATION COPY\nReference: ${reference}\n` + Object.entries(data).map(([key, value]) => `${key}: ${value}`).join('\n')],
          { type: 'text/plain;charset=utf-8' }
        );
        const url = URL.createObjectURL(receipt);
        const link = document.createElement('a');
        link.href = url;
        link.download = `${reference}.txt`;
        link.click();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      });

      message.append(heading, text, download);
      message.hidden = false;

      fetch(baseApiURL + '/api/admissions', {
        method: 'POST',
        body: new FormData(application)
      })
        .then(r => {
          if (r.status === 429) {
            text.textContent = translate('Too many applications were sent from this connection. Your application is saved on this browser; please try again in an hour or apply at the school office.', 'এই সংযোগ থেকে অনেকগুলো আবেদন পাঠানো হয়েছে। আপনার আবেদন এই ব্রাউজারে সংরক্ষিত আছে; এক ঘণ্টা পরে আবার চেষ্টা করুন অথবা স্কুল অফিসে আবেদন করুন।');
            return null;
          }
          return r.ok ? r.json() : null;
        })
        .then(res => {
          if (res && res.id) {
            text.textContent = translate(`Reference: ${res.id}. Your application has been submitted to the school office for review.`, `রেফারেন্স: ${res.id}। আপনার আবেদনটি পর্যালোচনার জন্য স্কুল অফিসে জমা হয়েছে।`);
          }
        })
        .catch(() => {});

    } catch {
      message.textContent = translate('The draft could not be saved. Browser storage may be unavailable. Your form has been kept; try the printable form instead.', 'খসড়া সংরক্ষণ করা যায়নি। ব্রাউজার স্টোরেজ অনুপলব্ধ হতে পারে। আপনার তথ্য ফর্মে আছে; প্রিন্টযোগ্য ফর্ম ব্যবহার করতে পারেন।');
    }

    message.focus();
  });

  application.elements.dob.addEventListener('input', () => application.elements.dob.setCustomValidity(''));

})();

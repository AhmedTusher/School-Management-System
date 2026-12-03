const menuBtn = document.getElementById("menuBtn");
const menuClose = document.getElementById("menuClose");
const menu = document.getElementById("menu");

if (menuBtn && menuClose && menu) {
  function setMenu(open) {
    menu.classList.toggle("open", open);
    document.body.classList.toggle("menu-open", open);
    menuBtn.setAttribute("aria-expanded", String(open));
  }
  menuBtn.addEventListener("click", () => setMenu(!menu.classList.contains("open")));
  menuClose.addEventListener("click", () => {
    setMenu(false);
    menuBtn.focus();
  });
  const links = menu.querySelectorAll("a");
  function updateActiveLink() {
    const currentPage = location.pathname.split("/").pop() || "home.html";
    links.forEach(link => {
      const target = new URL(link.href);
      const targetPage = target.pathname.split("/").pop();
      const matchingPage = targetPage === currentPage || (targetPage === "admission.html" && ["admission-process.html", "admission-form.html"].includes(currentPage));
      const active = matchingPage &&
        (currentPage !== "home.html" || target.hash === (location.hash || "#home"));
      link.classList.toggle("active", active);
      if (active) link.setAttribute("aria-current", currentPage !== "home.html" ? "page" : "location");
      else link.removeAttribute("aria-current");
    });
  }
  links.forEach(link => link.addEventListener("click", () => setMenu(false)));
  document.addEventListener("click", event => {
    if (menu.classList.contains("open") &&
        !menu.contains(event.target) && !menuBtn.contains(event.target)) {
      setMenu(false);
    }
  });
  document.addEventListener("keydown", event => {
    if (event.key === "Escape" && menu.classList.contains("open")) {
      setMenu(false);
      menuBtn.focus();
    }
  });
  window.addEventListener("hashchange", updateActiveLink);
  updateActiveLink();
}

const noticeListEl = document.getElementById("noticeList");
const noticeEmptyEl = document.getElementById("noticeEmptyState");
const noticeCountEl = document.getElementById("noticeCountBadge");

if (noticeListEl && noticeEmptyEl) {
  function escapeNoticeHTML(str) {
    const d = document.createElement("div");
    d.textContent = str || "";
    return d.innerHTML;
  }

  function formatNoticeDate(isoDate) {
    if (!isoDate) return "";
    const parts = String(isoDate).split("-");
    if (parts.length === 3) {
      const d = new Date(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]));
      if (!Number.isNaN(d.getTime())) {
        return d.toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
      }
    }
    return String(isoDate);
  }

  function renderNotices(notices) {
    if (!Array.isArray(notices)) return;
    if (noticeCountEl) {
      noticeCountEl.textContent = `${notices.length} ${notices.length === 1 ? "notice" : "notices"}`;
    }
    if (notices.length === 0) {
      noticeListEl.innerHTML = "";
      noticeListEl.hidden = true;
      noticeEmptyEl.hidden = false;
      return;
    }
    noticeListEl.hidden = false;
    noticeEmptyEl.hidden = true;
    const sorted = [...notices].sort((a, b) => {
      if (Boolean(a.isPinned) !== Boolean(b.isPinned)) {
        return a.isPinned ? -1 : 1;
      }
      return String(b.publishDate || "").localeCompare(String(a.publishDate || ""));
    });
    noticeListEl.innerHTML = sorted.map(n => {
      const pinnedClass = n.isPinned ? " is-pinned" : "";
      const pinnedBadge = n.isPinned ? `<span class="notice-pin-badge">📌 Pinned</span>` : "";
      const cat = escapeNoticeHTML(n.category || "General");
      const dateStr = escapeNoticeHTML(formatNoticeDate(n.publishDate));
      const rawDate = escapeNoticeHTML(n.publishDate || "");
      const attachmentLink = n.attachment
        ? `<a class="page-link notice-attachment-link" href="${escapeNoticeHTML(n.attachment)}">Download notice attachment →</a>`
        : "";
      return `
        <article class="notice-item${pinnedClass}">
          <div class="notice-item-meta">
            ${pinnedBadge}
            <span class="notice-category-badge" data-category="${cat}">${cat}</span>
            <time class="notice-date" datetime="${rawDate}">${dateStr}</time>
          </div>
          <h3>${escapeNoticeHTML(n.title)}</h3>
          <p>${escapeNoticeHTML(n.summary)}</p>
          ${attachmentLink}
        </article>`;
    }).join("");
  }

  const noticeApiURL = (location.protocol === "file:" || (["localhost", "127.0.0.1", "[::1]"].includes(location.hostname) && location.port !== "8080"))
    ? "http://localhost:8080/api/notices"
    : "/api/notices";

  fetch(noticeApiURL, { cache: "no-store" })
    .then(r => (r.ok ? r.json() : null))
    .then(data => {
      if (Array.isArray(data)) renderNotices(data);
    })
    .catch(() => {});
}

const galleryGridEl = document.getElementById("galleryGrid");
if (galleryGridEl) {
  function escapeGalleryHTML(str) {
    const d = document.createElement("div");
    d.textContent = str || "";
    return d.innerHTML;
  }

  const galleryApiURL = (location.protocol === "file:" || (["localhost", "127.0.0.1", "[::1]"].includes(location.hostname) && location.port !== "8080"))
    ? "http://localhost:8080/api/gallery"
    : "/api/gallery";

  fetch(galleryApiURL, { cache: "no-store" })
    .then(r => (r.ok ? r.json() : null))
    .then(items => {
      if (!Array.isArray(items)) return;
      galleryGridEl.querySelectorAll("figure.gallery-card").forEach(el => el.remove());
      const html = items.map(item => {
        const src = escapeGalleryHTML(item.image);
        const title = escapeGalleryHTML(item.title);
        return `<figure class="gallery-card" data-uploaded-gallery="1">
          <a href="${src}" aria-label="View ${title}">
            <img src="${src}" alt="${title}" loading="lazy" decoding="async" width="800" height="600" />
          </a>
          <figcaption>${title}</figcaption>
        </figure>`;
      }).join("");
      galleryGridEl.insertAdjacentHTML("beforeend", html);
    })
    .catch(() => {});
}

const achievementGridEl = document.getElementById("achievementGrid");
if (achievementGridEl) {
  function escapeAchHTML(str) {
    const d = document.createElement("div");
    d.textContent = str || "";
    return d.innerHTML;
  }

  const achApiURL = (location.protocol === "file:" || (["localhost", "127.0.0.1", "[::1]"].includes(location.hostname) && location.port !== "8080"))
    ? "http://localhost:8080/api/achievements"
    : "/api/achievements";

  fetch(achApiURL, { cache: "no-store" })
    .then(r => (r.ok ? r.json() : null))
    .then(items => {
      if (!Array.isArray(items)) return;
      const html = items.map(item => {
        const src = escapeAchHTML(item.imagePath);
        const title = escapeAchHTML(item.title);
        const cat = escapeAchHTML(item.category);
        const desc = escapeAchHTML(item.description);
        return `<article class="info-panel achievement-card" data-uploaded-achievement="1">
          <img src="${src}" alt="${title}" width="800" height="600" loading="lazy" />
          <div>
            <span class="eyebrow">${cat}</span>
            <h2>${title}</h2>
            <p>${desc}</p>
          </div>
        </article>`;
      }).join("");
      achievementGridEl.innerHTML = html;
    })
    .catch(() => {});
}

// ----------------------------------------------------------------
// Home page statistics & About page leadership portraits / quotes
// ----------------------------------------------------------------

const statStudentsEl = document.getElementById("statStudents");
const statTeachersEl = document.getElementById("statTeachers");
const statStaffEl = document.getElementById("statStaff");

const homeContactPhoneEl = document.getElementById("homeContactPhone");
const homeContactEmailEl = document.getElementById("homeContactEmail");
const contactPhoneLinkEl = document.getElementById("contactPhoneLink");
const contactEmailLinkEl = document.getElementById("contactEmailLink");
const contactAddressTextEl = document.getElementById("contactAddressText");
const contactHoursTextEl = document.getElementById("contactHoursText");
const contactFacebookLinkEl = document.getElementById("contactFacebookLink");
const contactInstagramLinkEl = document.getElementById("contactInstagramLink");
const homeFacebookLinkEl = document.getElementById("homeFacebookLink");
const homeInstagramLinkEl = document.getElementById("homeInstagramLink");
const footerPhoneTextEl = document.getElementById("footerPhoneText");
const footerEmailLinkEl = document.getElementById("footerEmailLink");
const footerAddressTextEl = document.getElementById("footerAddressText");

const leadershipGridEl = document.getElementById("leadershipGrid");
const aboutChairImgEl = document.getElementById("aboutChairpersonImg");
const aboutChairNameEl = document.getElementById("aboutChairpersonName");
const aboutChairRoleEl = document.getElementById("aboutChairpersonRole");
const aboutChairMsgEl = document.getElementById("aboutChairpersonMsg");

const aboutHeadImgEl = document.getElementById("aboutHeadTeacherImg");
const aboutHeadNameEl = document.getElementById("aboutHeadTeacherName");
const aboutHeadRoleEl = document.getElementById("aboutHeadTeacherRole");
const aboutHeadMsgEl = document.getElementById("aboutHeadTeacherMsg");

if ((statStudentsEl && statTeachersEl && statStaffEl) || leadershipGridEl || contactPhoneLinkEl || homeContactPhoneEl) {

  let latestStats = null;

  const DEFAULT_CHAIR_MSG = "Education is part of life itself. Alongside academic learning, the school aims to support students’ personal development, creativity and confidence, helping them discover their abilities.\n\nA supportive learning environment brings together study, sports, cultural activities and co-curricular opportunities. The message emphasises developing students’ physical and mental abilities through participation and care.";
  const DEFAULT_HEAD_MSG = "Science and information technology have an important place in education. The school’s website is intended to connect students, teachers, guardians and former students with information about learning, examinations, results and school activities.\n\nThe message calls for cooperation from teachers, students, guardians and the wider community to help learners become knowledgeable, responsible citizens and contribute to the country’s development.";
  const DEFAULT_CONTACT_ADDR = "S. M. Pilot Model School, Bancharampur, Brahmanbaria, Bangladesh.";
  const DEFAULT_CONTACT_HOURS = "Sunday – Thursday, 9:00 AM – 4:00 PM (Closed Friday & Saturday)";

  /*
   * escapeStatsHTML safely escapes dynamic text for quote card markup
   */
  function escapeStatsHTML(str) {
    const d = document.createElement("div");
    d.textContent = str || "";
    return d.innerHTML;
  }

  /*
   * renderParagraphs splits multi-line quote text into <p> elements
   */
  function renderParagraphs(container, text) {
    container.replaceChildren();

    String(text || "")
      .split(/\r?\n+/)
      .map(s => s.trim())
      .filter(Boolean)
      .forEach(line => {
        const p = document.createElement("p");
        p.textContent = line;
        container.appendChild(p);
      });
  }

  /*
   * renderStats updates home page numbers and about.html leadership cards
   */
  function renderStats() {
    if (!latestStats) return;

    const isBn = document.documentElement.lang === "bn";
    const loc = isBn ? "bn-BD" : "en-US";

    // update home page counters if present
    if (statStudentsEl && statTeachersEl && statStaffEl) {
      if (Number.isInteger(latestStats.totalStudents)) {
        statStudentsEl.textContent = latestStats.totalStudents.toLocaleString(loc);
      }

      if (Number.isInteger(latestStats.totalTeachers)) {
        statTeachersEl.textContent = latestStats.totalTeachers.toLocaleString(loc);
      }

      if (Number.isInteger(latestStats.totalStaff)) {
        statStaffEl.textContent = latestStats.totalStaff.toLocaleString(loc);
      }
    }

    // update home footer and public contact page fields
    if (latestStats.contactPhone) {
      const telHref = "tel:" + latestStats.contactPhone.replace(/[^+\d]/g, "");

      if (homeContactPhoneEl) {
        homeContactPhoneEl.textContent = latestStats.contactPhone;
      }

      if (contactPhoneLinkEl) {
        contactPhoneLinkEl.textContent = latestStats.contactPhone;
        contactPhoneLinkEl.href = telHref;
      }

      if (footerPhoneTextEl) {
        footerPhoneTextEl.textContent = latestStats.contactPhone;
        footerPhoneTextEl.href = telHref;
      }
    }

    if (latestStats.contactEmail) {
      const mailHref = "mailto:" + latestStats.contactEmail;

      if (homeContactEmailEl) {
        homeContactEmailEl.textContent = latestStats.contactEmail;
        homeContactEmailEl.href = mailHref;
      }

      if (contactEmailLinkEl) {
        contactEmailLinkEl.textContent = latestStats.contactEmail;
        contactEmailLinkEl.href = mailHref;
      }

      if (footerEmailLinkEl) {
        footerEmailLinkEl.textContent = latestStats.contactEmail;
        footerEmailLinkEl.href = mailHref;
      }
    }

    if (latestStats.contactAddress && (!isBn || latestStats.contactAddress !== DEFAULT_CONTACT_ADDR)) {
      if (contactAddressTextEl) {
        contactAddressTextEl.textContent = latestStats.contactAddress;
      }

      if (footerAddressTextEl) {
        footerAddressTextEl.textContent = latestStats.contactAddress;
      }
    }

    if (contactHoursTextEl && latestStats.contactHours && (!isBn || latestStats.contactHours !== DEFAULT_CONTACT_HOURS)) {
      contactHoursTextEl.textContent = latestStats.contactHours;
    }

    for (const el of [contactFacebookLinkEl, homeFacebookLinkEl]) {
      if (!el) continue;

      if (latestStats.contactFacebook) {
        el.href = latestStats.contactFacebook;
        el.hidden = false;
      } else {
        el.hidden = true;
      }
    }

    for (const el of [contactInstagramLinkEl, homeInstagramLinkEl]) {
      if (!el) continue;

      if (latestStats.contactInstagram) {
        el.href = latestStats.contactInstagram;
        el.hidden = false;
      } else {
        el.hidden = true;
      }
    }

    if (!leadershipGridEl) return;

    // update UNO / Chairperson card
    if (aboutChairImgEl && latestStats.chairpersonImage) {
      aboutChairImgEl.src = latestStats.chairpersonImage;
    }

    if (aboutChairNameEl && latestStats.chairpersonName && (!isBn || latestStats.chairpersonName !== "Ferdous Ara")) {
      aboutChairNameEl.textContent = latestStats.chairpersonName;
    }

    if (aboutChairRoleEl && latestStats.chairpersonRole && (!isBn || latestStats.chairpersonRole !== "Chairperson · Upazila Nirbahi Officer, Bancharampur")) {
      aboutChairRoleEl.textContent = latestStats.chairpersonRole;
    }

    if (aboutChairMsgEl && latestStats.chairpersonMessage && latestStats.chairpersonMessage !== DEFAULT_CHAIR_MSG) {
      renderParagraphs(aboutChairMsgEl, latestStats.chairpersonMessage);
    }

    // update Head Teacher card
    if (aboutHeadImgEl && latestStats.headTeacherImage) {
      aboutHeadImgEl.src = latestStats.headTeacherImage;
    }

    if (aboutHeadNameEl && latestStats.headTeacherName && (!isBn || latestStats.headTeacherName !== "Mohammad Atikur Rahman")) {
      aboutHeadNameEl.textContent = latestStats.headTeacherName;
    }

    if (aboutHeadRoleEl && latestStats.headTeacherRole && (!isBn || latestStats.headTeacherRole !== "Head Teacher")) {
      aboutHeadRoleEl.textContent = latestStats.headTeacherRole;
    }

    if (aboutHeadMsgEl && latestStats.headTeacherMessage && latestStats.headTeacherMessage !== DEFAULT_HEAD_MSG) {
      renderParagraphs(aboutHeadMsgEl, latestStats.headTeacherMessage);
    }

    // render any extra leadership quote cards added from /admin?tab=about
    leadershipGridEl.querySelectorAll("[data-extra-quote]").forEach(el => el.remove());

    if (Array.isArray(latestStats.extraLeadershipQuotes) && latestStats.extraLeadershipQuotes.length > 0) {
      const extraHtml = latestStats.extraLeadershipQuotes.map(q => {
        const paras = String(q.message || "")
          .split(/\r?\n+/)
          .map(s => s.trim())
          .filter(Boolean)
          .map(line => `<p>${escapeStatsHTML(line)}</p>`)
          .join("");

        const imgSrc = escapeStatsHTML(q.image || "images/teachers/sample-teacher-3.png");

        return `<article class="leadership-message" data-extra-quote="1">
          <figure class="leadership-portrait">
            <img src="${imgSrc}" alt="${escapeStatsHTML(q.name)}" width="800" height="1000" loading="lazy" />
          </figure>
          <span class="eyebrow">${escapeStatsHTML(q.badge || "Leadership message")}</span>
          <h3>${escapeStatsHTML(q.name)}</h3>
          <p class="message-role">${escapeStatsHTML(q.role)}</p>
          ${paras}
        </article>`;
      }).join("");

      leadershipGridEl.insertAdjacentHTML("beforeend", extraHtml);
    }
  }

  document.addEventListener("schoollanguagechange", renderStats);

  const statsApiURL = (location.protocol === "file:" || (["localhost", "127.0.0.1", "[::1]"].includes(location.hostname) && location.port !== "8080"))
    ? "http://localhost:8080/api/stats"
    : "/api/stats";

  fetch(statsApiURL, { cache: "no-store" })
    .then(r => (r.ok ? r.json() : null))
    .then(data => {
      if (data && typeof data === "object") {
        latestStats = data;
        renderStats();
      }
    })
    .catch(() => {});
}

// ----------------------------------------------------------------
// Contact page enquiry form submission (/api/contacts)
// ----------------------------------------------------------------

const contactFormEl = document.getElementById("contactForm");
const contactFormStatusEl = document.getElementById("contactFormStatus");

if (contactFormEl && contactFormStatusEl) {
  const contactApiURL = (location.protocol === "file:" || (["localhost", "127.0.0.1", "[::1]"].includes(location.hostname) && location.port !== "8080"))
    ? "http://localhost:8080/api/contacts"
    : "/api/contacts";

  contactFormEl.addEventListener("submit", async event => {
    event.preventDefault();

    const isBn = document.documentElement.lang === "bn";
    const submitBtn = contactFormEl.querySelector("button[type=\"submit\"]");
    const payload = {
      name: (contactFormEl.elements.name.value || "").trim(),
      phone: (contactFormEl.elements.phone.value || "").trim(),
      email: (contactFormEl.elements.email.value || "").trim(),
      subject: (contactFormEl.elements.subject.value || "").trim(),
      message: (contactFormEl.elements.message.value || "").trim()
    };

    contactFormStatusEl.hidden = true;
    contactFormStatusEl.classList.remove("is-error");

    if (submitBtn) submitBtn.disabled = true;

    try {
      const res = await fetch(contactApiURL, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload)
      });

      const data = await res.json().catch(() => null);

      if (!res.ok || !data || !data.id) {
        throw new Error("Submit failed");
      }

      contactFormStatusEl.textContent = isBn
        ? `আপনার বার্তা স্কুল অফিসে পাঠানো হয়েছে (রেফারেন্স: ${data.id})। শীঘ্রই যোগাযোগ করা হবে।`
        : `Thank you! Your message has been sent to the school office (Reference: ${data.id}).`;
      contactFormStatusEl.hidden = false;
      contactFormEl.reset();
    } catch {
      contactFormStatusEl.textContent = isBn
        ? "বার্তা পাঠানো যায়নি। অনুগ্রহ করে সব প্রয়োজনীয় ঘর পূরণ করে আবার চেষ্টা করুন।"
        : "Unable to send message right now. Please check all required fields and try again.";
      contactFormStatusEl.classList.add("is-error");
      contactFormStatusEl.hidden = false;
    } finally {
      if (submitBtn) submitBtn.disabled = false;
    }
  });
}

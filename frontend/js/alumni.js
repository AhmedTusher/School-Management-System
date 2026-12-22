(() => {
  const directory = document.getElementById("alumniDirectory");
  const message = document.getElementById("alumniDirectoryMessage");
  if (!directory) return;

  const initials = (name) => String(name || "?").trim().split(/\s+/).slice(0, 2).map((part) => part[0] || "").join("").toUpperCase();
  const addText = (parent, tag, text, className = "") => {
    const element = document.createElement(tag);
    element.textContent = text || "";
    if (className) element.className = className;
    parent.append(element);
  };

  fetch("/api/alumni", { cache: "no-store" })
    .then((response) => {
      if (!response.ok) throw new Error("Unable to load approved alumni.");
      return response.json();
    })
    .then((alumni) => {
      directory.replaceChildren();
      if (!Array.isArray(alumni) || alumni.length === 0) {
        message.hidden = false;
        message.textContent = "Our alumni directory is growing. Be among the first to register. / আমাদের প্রাক্তন শিক্ষার্থী ডিরেক্টরি তৈরি হচ্ছে—প্রথমদের একজন হয়ে নিবন্ধন করুন।";
        return;
      }
      message.hidden = true;
      const batches = new Map();
      alumni.forEach((person) => {
        const year = Number(person.batchYear) > 0 ? String(person.batchYear) : "unknown";
        if (!batches.has(year)) batches.set(year, []);
        batches.get(year).push(person);
      });

      batches.forEach((people, year) => {
        const group = document.createElement("section");
        group.className = "alumni-batch-group";
        const heading = document.createElement("h3");
        heading.className = "alumni-batch-heading";
        heading.textContent = year === "unknown" ? "Batch year not provided" : "Batch " + year;
        group.append(heading);
        const batchDirectory = document.createElement("div");
        batchDirectory.className = "alumni-batch-directory";

        people.forEach((person) => {
        const card = document.createElement("article");
        card.className = "alumni-profile-card";
        const photo = document.createElement("div");
        photo.className = "alumni-profile-photo";
        const avatar = document.createElement("span");
        avatar.className = "alumni-avatar";
        avatar.textContent = initials(person.name);
        photo.append(avatar);
        if (person.photo) {
          const image = document.createElement("img");
          image.src = "/" + person.photo;
          image.alt = person.name + " profile";
          image.loading = "lazy";
          image.onerror = () => image.remove();
          photo.append(image);
        }
        card.append(photo);
        const details = document.createElement("div");
        details.className = "alumni-profile-details";
        addText(details, "h3", person.name);
        addText(details, "p", person.university, "alumni-profile-university");
        addText(details, "p", person.currentAddress, "alumni-profile-address");
        if (person.foreign) addText(details, "p", "Living abroad: " + person.foreign, "alumni-profile-meta");
        if (person.currentlyWorkingIn) addText(details, "p", "Currently working in: " + person.currentlyWorkingIn, "alumni-profile-meta");
        card.append(details);
        batchDirectory.append(card);
        });
        group.append(batchDirectory);
        directory.append(group);
      });
    })
    .catch(() => {
      message.hidden = false;
      message.textContent = "Unable to load the alumni directory right now. / ডিরেক্টরি লোড করা যাচ্ছে না।";
    });
})();

(() => {
  const form = document.getElementById("alumniRegistrationForm");
  const message = document.getElementById("alumniFormMessage");
  const email = document.getElementById("alumniEmail");

  email.addEventListener("input", () => email.setCustomValidity(""));
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!form.reportValidity()) {
      message.textContent = "Complete the required fields and enter a valid email. / আবশ্যক তথ্য পূরণ করুন এবং সঠিক ইমেইল লিখুন।";
      message.classList.add("is-error");
      return;
    }
    message.classList.remove("is-error");
    message.textContent = "Submitting your registration… / আপনার নিবন্ধন জমা হচ্ছে…";
    const values = new FormData(form);
    try {
      const response = await fetch("/api/alumni", {
        method: "POST",
        body: values,
      });
      if (response.status === 409) throw new Error("This email is already registered. / এই ইমেইল দিয়ে আগে নিবন্ধন করা হয়েছে।");
      if (!response.ok) {
        const detail = (await response.text()).trim();
        throw new Error((detail || "Please check your details and try again.") + " / অনুগ্রহ করে তথ্য যাচাই করে আবার চেষ্টা করুন।");
      }
      const result = await response.json();
      message.textContent = (result.message || "Registration received and pending approval.") + " / নিবন্ধন গ্রহণ করা হয়েছে; অনুমোদনের অপেক্ষায় রয়েছে।";
      form.reset();
    } catch (error) {
      message.textContent = error.message || "Unable to submit right now. Please try again. / এই মুহূর্তে জমা দেওয়া যাচ্ছে না; আবার চেষ্টা করুন।";
      message.classList.add("is-error");
    }
  });
})();

const recitalForm = document.querySelector(".recital-form");
recitalForm?.addEventListener("submit", validateForm);

const validInstruments = ["bass", "cello", "clarinet", "drums", "guitar", "oboe", "piano", "saxophone", "trumpet", "trombone", "tuba", "ukulele", "voice", "viola", "violin"]

const errName = document.getElementById("name-error");
const errAge = document.getElementById("age-error");
const errEmail = document.getElementById("email-error");
const errInstrument = document.getElementById("instrument-error");
const errSong = document.getElementById("song-error");
const errComposer = document.getElementById("composer-error");
const errList = [errName, errAge, errEmail, errInstrument, errSong, errComposer];

function validateForm(e) {
  e.preventDefault();

  const name = recitalForm.querySelector("#name").value.trim();
  const ageStr = recitalForm.querySelector("#age").value.trim();
  const age = parseInt(ageStr, 10);
  const email = recitalForm.querySelector("#email").value.trim();
  const instrumentInput = recitalForm.querySelector("#instrument")
  const instrument = instrumentInput.value.trim().toLowerCase();
  const song = recitalForm.querySelector("#song").value.trim();
  const composer = recitalForm.querySelector("#composer").value.trim();

  // Clear all error vals upon submission
  errList.forEach((err) => {
    err.textContent = "";
  });

  if (!name) {
    errName.textContent = "Name cannot be empty"
  }

  switch (true) {
    case Number.isNaN(age): {
      errAge.textContent = "Must enter a number"
      break;
    }
    case age < 3: {
      errAge.textContent = "Must be at least 3 years old"
      break;
    }
    case age > 120: {
      errAge.textContent = "Invalid age"
      break;
    }
  }

  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
    errEmail.textContent = "Invalid email";
  }


  if (!instrument) {
    errInstrument.textContent = "Instrument cannot be empty"
  } else if (!validInstruments.includes(instrument)) {
    errInstrument.textContent = "Must select from the dropdown list"
    instrumentInput.value = "";
  }

  if (!song) {
    errSong.textContent = "Song cannot be empty"
  }

  if (!composer) {
    errComposer.textContent = "Composer cannot be empty"
  }

  const totalErrs = errList.filter((err) => {
    return err.textContent !== "";
  });
  if (totalErrs.length > 0) {
    return;
  }

  recitalForm.submit();
}

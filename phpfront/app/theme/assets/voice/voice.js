// voice: dictation, transcribed on this instance or on the device.
//
// The orb in the corner opens the window: the avatar at full size, the words
// under it, and two actions, the stage and back. The microphone opens once and
// the stream feeds two things, an analyser whose level drives the avatar and a
// worklet that collects the samples, so the recording can be kept beside the
// words it came out as.
//
// Where the stt integration is set up the server is the transcriber: the
// recording goes to /api/voice/transcribe once, whole, when it ends. A
// recording is never cut into pieces: a cut lands mid-word, each piece is a
// whisper run of its own on the instance, and the words of one arrive while
// the next sentence is still being said. The device's own recogniser then
// stays shut for a recording, so one transcript is built and not two.
//
// A press ends the recording and sends it: the stage is the one act, and pause
// is for a fault and a page sent to the background.
//
// Wake starts a recording on a name the reader says, with the window open or
// shut. The page keeps the microphone open, reads what it hears a piece at a
// time and throws every piece away; a piece holding the name of a user the
// window may call starts the recording at the sentence that name is in, with
// that user picked. HOLD of dead air ends it and sends it, so a question is
// asked and answered with no press at all. Nothing of the listening is kept,
// sent or written: a piece with no name in it is dropped where it is read,
// and nothing but the listener posts while a microphone is open.
//
// Nothing is fed forward while the microphone is open. A reply that lands
// during a recording waits, its question card waits with it, and the audio of
// it plays once the recording has gone. The words and the clip go to the .txt
// and the .wav of the recording when it ends, and the prompt is written from
// the same words.
//
// A reply that holds a form block is a question. The card opens over the
// window with one field on it, its options as buttons, and Submit and Cancel;
// the answers go back as the next thing said. The server parses the yaml, so
// the dialect lives in form/ and this file holds no parser.
//
// Nothing reaches a run while you talk. Interim results are drawn in the
// window; the only write is taskUI.paste on send, which is the whole of the
// interface this file has. There is no path from the recogniser to the socket.
//
// Send goes to the run when one is attached and takes input, to Claude
// otherwise, and to a board note where no Claude integration is set up: the
// window then says so and the thread page plays the clip beside its words.
//
// Everything but a run goes to one thread, which is the session: the first
// clip opens it and every later one replies in it. With a coding harness it is
// a prompt thread, Claude reads the conversation so far and holds the task
// tools, and the window follows it over the notes event stream, so a reply
// written after the work finishes arrives and plays on its own. Without one it
// is a board note and there is no reply to wait for. A device with no
// recogniser sends the clip alone and the session transcribes it. See
// docs/guide/voice.md.
(function (TAP) {
  "use strict";

  // setIcon swaps the icon host, or the icon inside it, draws.
  function setIcon(host, name) {
    if (!host) return;
    var el = host.classList.contains("ic") ? host : host.querySelector(".ic");
    if (!el) return;
    Array.prototype.slice.call(el.classList).forEach(function (cls) {
      if (cls.indexOf("ic-") === 0) el.classList.remove(cls);
    });
    el.classList.add("ic-" + String(name).replace(/^i-/, ""));
  }

  var overlay = document.getElementById("voice-overlay");
  var orb = document.getElementById("voice-orb");
  if (!overlay || !orb || !window.taskUI) return;

  var canAgent = overlay.hasAttribute("data-claude");
  var canNote = overlay.hasAttribute("data-note-edit");

  var dialog = document.getElementById("run-dialog");
  var mic = document.getElementById("run-mic");
  var stage = document.getElementById("voice-stage");
  var said = document.getElementById("voice-said");
  var where = document.getElementById("voice-where");
  var discardBtn = document.getElementById("voice-discard");
  var avatar = document.getElementById("voice-avatar");
  var agent = document.getElementById("voice-agent");
  var chat = document.getElementById("voice-chat");
  var wakeBtn = document.getElementById("voice-wake");
  if (!stage || !discardBtn) return;
  var acts = discardBtn.parentNode;
  var quiz = document.getElementById("voice-quiz");
  var quizCount = document.getElementById("voice-quiz-count");
  var quizAsk = document.getElementById("voice-quiz-ask");
  var quizPicks = document.getElementById("voice-quiz-picks");
  var quizHelp = document.getElementById("voice-quiz-help");
  var quizSubmit = document.getElementById("voice-quiz-submit");
  var quizCancel = document.getElementById("voice-quiz-cancel");
  if (!quiz || !quizPicks || !quizSubmit || !quizCancel) return;

  // RATE is the sample rate the recording is written at. 16 kHz mono is what a
  // transcriber reads: Whisper and wav2vec both resample to it, so capturing
  // more buys a later pass nothing. Raise it to 48000 to make the file worth
  // listening to, at three times the bytes.
  var RATE = 16000;

  // MAX bounds a recording at the artifact endpoint's own limit, 16 MiB, so a
  // dictation left running cannot fail its upload after the fact.
  var MAX = 16 << 20;

  // WAKE is how long a piece of the listening runs before it is read for a
  // name. Two seconds is a name and the word or two around it, and a quiet
  // room posts nothing at all.
  var WAKE = 2000;

  // HOLD is the dead air that ends a recording the name started: long
  // enough to think mid sentence, short enough to answer. A press still
  // ends one a press began, however long the quiet runs.
  var HOLD = 5000;

  // SLOW is the round trip over a listener's piece that turns the switch
  // off. Past it the instance holds a core for every piece, and a name
  // reaches the window minutes late.
  var SLOW = 8000;

  // WORD is the shortest name a listener acts on. A two letter name is a
  // word of English as well, and the listener cannot tell the two apart.
  var WORD = 3;

  // VOICE is the level, 0 to 1, over which the microphone holds a voice.
  // Under it the room is all there is.
  var VOICE = 0.06;

  // GAP is the quiet that makes the next voice a new sentence. A recording
  // a name opens starts at that sentence, so it holds the name and the
  // words around it and nothing of the minutes before.
  var GAP = 600;

  // WAKEKEY remembers the wake switch between windows and pages, so hands
  // free is one press ever.
  var WAKEKEY = "task-ui.voice.wake";

  // BRIEF opens the session, once, with the first thing said into it. The
  // thread that follows is one conversation: Claude reads everything said in
  // it so far, holds the task tools, and may reply again long after the
  // first answer. A later reply is how finished work reaches the window.
  var BRIEF = [
    "You are answering by voice, in a window that plays what you write here.",
    "",
    "Every reply: two or three spoken sentences, plain words, no markdown, no lists, no code.",
    "You hold the task tools. Run jobs, start workflows and read artifacts to answer or to do what is asked.",
    "Work that takes a while: leave one sentence with note_comment saying what you started, do the work,",
    "then answer with what came of it. Both reach the window, the second whenever it is ready.",
    "After each reply, write the same sentences to <base>.N.reply.txt with write_artifact, N counting",
    "your replies in this thread from 1, then run the speak job of titpetric/stt so the window has the",
    "audio. The window plays <base>.N.reply.wav and nothing else, so a reply without one is never heard.",
    "",
    "To ask me something, end the reply with a ```ask block: one field per question, component bool for",
    "a yes or no, choice with options for a pick, multi for several, text for words. The window draws it",
    "a question at a time as buttons and sends the answers back as my next message. Ask a questionnaire",
    "as one block of many short fields, with when: <key>=<value> on a field that follows from an answer,",
    "and submit.prompt as the sentence you want the answers read back in, {{key}} for each.",
  ].join("\n");

  // HEARD rides with a clip nothing could transcribe: the words it holds are
  // the question, so the session reads them first. KEPT rides with one the
  // words already cover: no second pass over the same audio.
  var HEARD = "The clip is at <clip>.wav. Transcribe it with the transcribe-audio workflow and answer what it asks.";

  var KEPT = "The recording is at <clip>.wav, already transcribed as the words above.";

  // STAGES name what the thread is doing while nothing has come back.
  var STAGES = ["Transcribing", "Thinking", "Speaking"];

  // TRIES is how many times a reply's audio is looked for, the first ten
  // half a second apart and the rest every three seconds: piper takes
  // seconds over a sentence, and minutes the first time, downloading a voice.
  var TRIES = 120;

  var lang = document.documentElement.lang || navigator.language || "en-US";
  // canRecord is what the orb needs: a microphone and a secure page. ready is
  // the stronger claim, that this browser also transcribes on the device.
  var canRecord = !!(window.isSecureContext && navigator.mediaDevices &&
    navigator.mediaDevices.getUserMedia);
  var ready = null;     // null until probed, then true or false
  var install = false;  // the language needs fetching before the first press
  var rec = null;       // the recogniser while it runs
  var media = null;     // { stream, ctx, node } while the microphone is open
  var starting = false; // a press is waiting on the microphone to open
  var buffer = null;    // { frames, length, rate, cap } across every pause
  var raf = 0;
  var text = "";        // every final result since the last send
  var answer = "";      // the words the window shows: a transcript, a reply or a status
  var pending = false;  // a question is out and the window is following it
  var reply = "";       // the reply as audio the instance made, played when it lands
  var saved = false;    // a note or a message was saved, so the window shows its status
  var status = "";      // the line under the transcript, when the state has one of its own
  var ORB = null;       // theme/assets/voice/orb.json, once read
  var ORB_URL = TAP ? new URL("orb.json" + TAP.replace(/^[^?]*/, ""), TAP).href : "";
  var player = null;    // the element playing that audio
  var thread = "";      // the session, one thread for as long as the window is open
  var chatThread = false; // the session is a private chat, not a board note or a prompt
  var chatWith = "";    // the user a chat session talks to, empty for none
  var replyTo = "";     // the thread the reply box opened the window for
  var replyChannel = ""; // notes or chat, the channel of that reply
  var draftTo = null;   // a composer waiting for the words of a draft recording
  var inline = null;    // the microphone of a composer, recording without the window
  var stamp = "";       // the clip the session opened on, which names its audio
  var played = 0;       // how many answers of the thread have been played
  var source = null;    // the event stream the thread is followed over
  var gen = 0;          // a send or a discard retires the watch before it
  var since = 0;        // when the step the counter sits beside started
  var began = 0;        // when the act started, for the total beside the step
  var marks = [];       // every step of the act so far, as "Thinking 48s"
  var clock = 0;        // the interval writing the counter
  var doing = "";       // the step the counter sits beside
  var failed = false;   // the run ended and left nothing beside the recording
  var server = null;    // null until asked, then whether the server transcribes
  var transcribing = false; // the clip is being read before it is sent
  var sent = 0;         // how many frames of the buffer have been posted
  var posting = 0;      // the interval posting the slices
  var flight = false;   // a slice is out and the next tick waits for it
  var quizzing = null;  // { form, values, at } while a question is open
  var wakeOn = false;   // the switch that lets a name start the recording
  var waking = false;   // the microphone is open and listening for one
  var freely = false;   // a name started this recording, so silence ends it
  var heardAt = 0;      // when the microphone last held a voice
  var spokeFrom = 0;    // the frame the voice being spoken started at
  var base = "";        // where this recording's files go, taken at its start
  var holding = "";     // a reply that landed while recording, played after
  var holdingAt = 0;    // which answer of the thread that reply is
  var holdingChat = null; // a chat message that landed while recording
  var tending = 0;      // the interval that opens and shuts the listener
  var dragging = 0;     // pieces in a row the instance read slowly

  // ------------------------------------------------------------------ gate

  // paint is the only writer of what is visible to press. The orb shows
  // wherever a microphone can be opened, whether or not this browser can
  // transcribe: without a recogniser the press still records, and the
  // transcript comes from the workflow that reads the artifact later. The run
  // window's own button shows on top of that when the run takes input,
  // because a modal run window puts the orb behind its backdrop.
  function paint() {
    orb.hidden = !canRecord;
    if (ORB && ORB.orb) {
      orb.className = ORB.orb.class || "voice-orb";
      orb.title = waking ? (ORB.orb.listeningTitle || ORB.orb.title) : ORB.orb.title;
      orb.setAttribute("aria-label", orb.title);
      setIcon(orb, ORB.orb.icon || "mic");
      orb.classList.toggle(ORB.orb.listeningClass || "listening", waking);
    } else {
      orb.title = orbTitle();
      orb.setAttribute("aria-label", orb.title);
    }
    if (mic) mic.hidden = !(canRecord && mic.dataset.allowed);
    if (!wakeBtn) return;
    // The switch shows where a name can be heard at all, which takes a
    // transcriber and an agent to call.
    wakeBtn.hidden = !(canAgent && canRecord && (server || ready));
    wakeBtn.setAttribute("aria-pressed", wakeOn ? "true" : "false");
    wakeBtn.classList.toggle("on", wakeOn);
  }

  // orbTitle names the corner orb for the target the page offers: a note, a prompt or the raw recording.
  function orbTitle() {
    if (waking) return "Listening for a name";
    if (!canAgent) return "Record a note";
    return ready || server ? "Dictate" : "Record";
  }

  // probe settles once whether this browser transcribes without sending the
  // audio anywhere. A language that is downloadable counts: the first press
  // installs it. Anything else records and nothing more, since the
  // alternative is sending the audio to a transcriber elsewhere.
  function probe() {
    if (ready !== null) {
      paint();
      return;
    }
    ready = false;
    paint();
    var SR = window.SpeechRecognition;
    if (!SR || !SR.available || !window.isSecureContext) {
      console.info(!SR || !SR.available
        ? "voice: no on-device speech recognition here, recording only"
        : "voice: a secure origin is needed, recording only");
      return;
    }
    SR.available({ langs: [lang], processLocally: true }).then(function (state) {
      ready = state === "available" || state === "downloadable";
      if (!ready) console.info("voice: no on-device language for " + lang + ", state " + state + ", recording only");
      install = state === "downloadable";
      paint();
    }, function () {
      paint();
    });
  }

  // ----------------------------------------------------------------- level

  // level reads the microphone each frame and sets the avatar's level, which
  // swells the orb at its centre and lets it down again in silence.
  function level(analyser) {
    var buf = new Float32Array(analyser.fftSize);
    var smoothed = 0;
    var tick = function () {
      analyser.getFloatTimeDomainData(buf);
      var sum = 0;
      for (var i = 0; i < buf.length; i++) sum += buf[i] * buf[i];
      var rms = Math.sqrt(sum / buf.length);
      // A voice sits well below full scale, so lift it and clamp; smoothing
      // keeps the glow from flickering on each frame's noise.
      var now = Math.min(1, rms * 7);
      smoothed += (now - smoothed) * (now > smoothed ? 0.5 : 0.12);
      // The frame's own level says whether a voice is there, and the
      // smoothed one draws the avatar: smoothing falls over a count of
      // frames, so on a page the browser is drawing slowly a sentence
      // would read as still running seconds after it ended.
      if (now > VOICE) {
        // A voice after a gap starts a sentence: the frame it starts at is
        // where a recording the name in it opens is trimmed back to.
        if (Date.now() - heardAt > GAP) spokeFrom = buffer ? buffer.frames.length : 0;
        heardAt = Date.now();
      }
      loud(smoothed);
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
  }

  // ----------------------------------------------------------------- audio

  // listen opens the microphone and keeps every sample. The worklet is the
  // file beside this one, found off this script's own src: the two front ends
  // serve the theme under different prefixes, and the page's CSP is
  // script-src 'self', which a blob: URL is not.
  // The ?v= of this script goes with it, so a changed worklet is a changed
  // URL and no browser answers it out of a cache.
  var WORKLET = TAP ? new URL("tap.js" + TAP.replace(/^[^?]*/, ""), TAP).href : "";

  // The gravity filter reads its displacement map off this script's own URL,
  // for the same reason the worklet does.
  if (TAP) {
    var field = document.getElementById("voice-well-map");
    if (field) field.setAttribute("href", new URL("well.png" + TAP.replace(/^[^?]*/, ""), TAP).href);
  }

  function listen() {
    return navigator.mediaDevices.getUserMedia({
      audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true },
    }).then(function (stream) {
      var ctx = new (window.AudioContext || window.webkitAudioContext)();
      var src = ctx.createMediaStreamSource(stream);
      var analyser = ctx.createAnalyser();
      analyser.fftSize = 1024;
      src.connect(analyser);
      media = { stream: stream, ctx: ctx };
      // The buffer outlives the stream, so a pause and a resume write one
      // file. cap bounds the frames whose bytes and RIFF header reach MAX.
      if (!buffer) {
        buffer = {
          frames: [], length: 0, rate: ctx.sampleRate,
          cap: Math.floor(((MAX - 44) / 2) * (ctx.sampleRate / RATE)),
        };
      }
      level(analyser);
      if (!WORKLET) return;
      return ctx.audioWorklet.addModule(WORKLET).then(function () {
        var node = new AudioWorkletNode(ctx, "tap");
        node.port.onmessage = function (event) {
          if (buffer && buffer.length < buffer.cap) {
            buffer.frames.push(event.data);
            buffer.length += event.data.length;
          }
        };
        src.connect(node);
        media.node = node;
      }, function (err) {
        // No worklet: the level still reads and the words still paste, and
        // the console names the recording that went nowhere.
        console.info("voice: no recording, the worklet did not load", err);
      });
    });
  }

  // release closes the microphone and leaves the buffer where it is.
  function release() {
    if (raf) cancelAnimationFrame(raf);
    raf = 0;
    loud(0);
    if (!media) return;
    if (media.node) media.node.port.onmessage = null;
    media.stream.getTracks().forEach(function (t) { t.stop(); });
    if (media.ctx.state !== "closed") media.ctx.close();
    media = null;
  }

  // wav writes the frames from until to as a RIFF file, mono, downsampled to
  // RATE, and the whole buffer with neither. Each output sample is the mean of
  // the source window behind it; one sample picked out of that window would
  // alias a voice badly.
  function wav(from, to) {
    if (!buffer || !buffer.length) return null;
    var frames = buffer.frames.slice(from || 0, to === undefined ? buffer.frames.length : to);
    var length = 0;
    frames.forEach(function (f) { length += f.length; });
    if (!length) return null;
    var all = new Float32Array(length);
    var at = 0;
    frames.forEach(function (f) { all.set(f, at); at += f.length; });
    var ratio = buffer.rate / RATE;
    var count = Math.floor(all.length / ratio);
    var out = new Int16Array(count);
    for (var i = 0; i < count; i++) {
      var from = Math.floor(i * ratio);
      var to = Math.min(all.length, Math.floor((i + 1) * ratio));
      var sum = 0;
      for (var j = from; j < to; j++) sum += all[j];
      var v = sum / Math.max(1, to - from);
      out[i] = Math.max(-1, Math.min(1, v)) * 0x7fff;
    }
    var buf = new ArrayBuffer(44 + out.length * 2);
    var view = new DataView(buf);
    var ascii = function (off, s) { for (var k = 0; k < s.length; k++) view.setUint8(off + k, s.charCodeAt(k)); };
    ascii(0, "RIFF");
    view.setUint32(4, 36 + out.length * 2, true);
    ascii(8, "WAVEfmt ");
    view.setUint32(16, 16, true);
    view.setUint16(20, 1, true);
    view.setUint16(22, 1, true);
    view.setUint32(24, RATE, true);
    view.setUint32(28, RATE * 2, true);
    view.setUint16(32, 2, true);
    view.setUint16(34, 16, true);
    ascii(36, "data");
    view.setUint32(40, out.length * 2, true);
    new Int16Array(buf, 44).set(out);
    return new Blob([buf], { type: "audio/wav" });
  }

  // -------------------------------------------------------------- sanitise

  // NAMED is every character that is not a letter, a digit, a space, an
  // apostrophe or a hyphen, written as the word for it.
  var NAMED = {
    ",": "comma", ".": "dot", "!": "exclamation", "?": "question",
    "#": "hash", "^": "caret", "`": "backtick", "$": "dollar",
    "|": "pipe", ";": "semicolon", "&": "ampersand", ":": "colon",
    "<": "less", ">": "greater", "(": "paren", ")": "paren",
    "{": "brace", "}": "brace", "[": "bracket", "]": "bracket",
    "*": "star", "~": "tilde", "/": "slash", "\\": "backslash",
    '"': "quote", "=": "equals", "%": "percent", "@": "at", "+": "plus",
  };

  // spoken returns the sentence as a reader of it writes it: one line, ASCII
  // letters and the punctuation NAMED knows, and no control character.
  function spoken(raw) {
    var out = "";
    // NFD splits an accented letter into its base and a combining mark, so an
    // accent the recogniser writes costs the mark and keeps the letter under
    // it. A letter with no ASCII base, and the mark itself, still go.
    var flat = String(raw || "")
      .normalize("NFD")
      .replace(/\p{M}/gu, "")
      .replace(/\s+/g, " ");
    for (var i = 0; i < flat.length; i++) {
      var ch = flat[i];
      var code = flat.charCodeAt(i);
      if (code < 0x20 || code === 0x7f) continue;
      if (/[A-Za-z0-9 '-]/.test(ch) || NAMED[ch]) out += ch;
    }
    return out.replace(/\s+/g, " ").trim();
  }

  // spell names every punctuation mark of a sentence, for a terminal: a mark
  // typed into a shell runs as itself.
  function spell(words) {
    var out = "";
    for (var i = 0; i < words.length; i++) {
      out += NAMED[words[i]] ? "[" + NAMED[words[i]] + "]" : words[i];
    }
    return out.replace(/\s+/g, " ").trim();
  }

  // ----------------------------------------------------------------- store

  // file returns the API path of a file of the artifact tree. The API answers
  // under one mount for both front ends, so the path is absolute.
  function file(rel) {
    return "/api/artifacts/files/" + rel;
  }

  // put writes one file into the artifact tree; false when the write failed.
  function put(rel, body, type) {
    return fetch(file(rel), {
      method: "PUT",
      credentials: "same-origin",
      headers: { "Content-Type": type },
      body: body,
    }).then(function (res) { return res.ok; }, function () { return false; });
  }

  // read returns a file of the artifact tree as the API describes it, or null
  // when it is not there yet, so the window can wait for a reply.
  function read(rel) {
    return fetch(file(rel), { credentials: "same-origin" })
      .then(function (res) { return res.ok ? res.json() : null; }, function () { return null; });
  }

  // clipAt is the path this recording's files share, taken at the first
  // write: the transcript has somewhere to go while it is still being said.
  function clipAt() {
    if (!base) base = "voice/" + new Date().toISOString().replace(/[:.]/g, "-").replace("Z", "");
    return base;
  }

  // keep writes the recording and the words under voice/ and returns the clip's path, or empty when the clip was not written.
  function keep(words) {
    var audio = wav();
    if (!audio) return Promise.resolve("");
    var at = clipAt();
    var writes = [put(at + ".wav", audio, "audio/wav")];
    if (words) writes.push(put(at + ".txt", words, "text/plain"));
    return Promise.all(writes).then(function (ok) {
      return ok[0] ? at : "";
    }, function () { return ""; });
  }

  // ------------------------------------------------------------- transcribe

  // asking settles once whether the server transcribes. It does when the stt
  // integration is set up, and then it is the transcriber: the words arrive
  // while the talking goes on and the device's own recogniser stays shut, so
  // one transcript is built and not two.
  function asking() {
    if (server !== null) return Promise.resolve(server);
    return fetch("/api/voice/ready", { credentials: "same-origin", headers: { Accept: "application/json" } })
      .then(function (res) { return res.ok ? res.json() : null; })
      .then(function (data) {
        server = !!(data && data.ready);
        paint();
        return server;
      }, function () {
        server = false;
        return false;
      });
  }

  // post sends a clip to be transcribed and answers with the words, empty
  // where the transcriber heard none and on a failure, which drops the
  // instance's transcriber for this page: the session is asked to read the
  // recording instead, as it is for a device that cannot.
  // draftPost sends a whole clip and answers with its words and the path it was kept at.
  function draftPost(clip) {
    return fetch("/api/voice/draft", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "audio/wav", Accept: "application/json" },
      body: clip,
    }).then(function (res) {
      if (!res.ok) throw new Error("the recording was not read");
      return res.json();
    });
  }

  // clipPost keeps a clip the browser transcribed, for an instance that does not transcribe.
  function clipPost(clip) {
    return fetch("/api/voice/clip", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "audio/wav", Accept: "application/json" },
      body: clip,
    }).then(function (res) {
      if (!res.ok) return {};
      return res.json();
    });
  }

  function post(clip) {
    flight = true;
    return fetch("/api/voice/transcribe", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "audio/wav", Accept: "application/json" },
      body: clip,
    }).then(function (res) {
      flight = false;
      // A busy transcriber is not a dead one: this piece goes unread and the
      // next one is posted as if the room had been quiet.
      if (res.status === 429) return { text: "" };
      if (!res.ok) throw new Error("the server did not transcribe the clip");
      return res.json();
    }).then(function (data) {
      return (data && data.text ? data.text : "").trim();
    }).catch(function (err) {
      flight = false;
      server = false;
      console.info("voice: the server stopped transcribing, the clip goes to the session", err);
      // A listener with no recogniser of its own now hears nothing: the switch goes off rather than holding the microphone open on a buffer nobody reads.
      if (waking && !rec) {
        switched(false);
        dress("The instance stopped transcribing. Hands free is off.");
      }
      return "";
    });
  }

  // reading transcribes the recording, once, when it ends. A recording is
  // never cut into pieces: a cut lands mid-word, every piece is a whisper
  // run of its own on the instance, and the words of one arrive while the
  // next sentence is still being said.
  function reading() {
    if (!server || !buffer || !buffer.frames.length) return Promise.resolve();
    var clip = wav();
    if (!clip) return Promise.resolve();
    return post(clip).then(function (words) {
      if (words) text += (text ? " " : "") + words;
    });
  }

  // slice reads one piece of the listening for a name. Nothing but this
  // posts while a microphone is open, and it keeps nothing: the frames it
  // reads are shed whether or not a name is in them.
  function slice() {
    if (flight || !server || !buffer || !waking) return;
    var to = buffer.frames.length;
    if (!to) return;
    // A listener reads speech: a piece nobody spoke into is dropped here,
    // and the instance transcribes none of it.
    if (Date.now() - heardAt > WAKE) {
      shed(to);
      return;
    }
    // It reads from the start of what it holds, bounded: where the
    // transcriber is slower than the talking, a piece would otherwise grow
    // with every round trip until it is minutes long and the name in it is
    // an hour old.
    var each = buffer.frames[0] ? buffer.frames[0].length : 128;
    var most = Math.ceil((buffer.rate * WAKE * 2) / (1000 * each));
    if (to > most) {
      shed(to - most);
      to = most;
    }
    var clip = wav(0, to);
    if (!clip) return;
    var went = Date.now();
    post(clip).then(function (words) {
      sent = to;
      if (!waking) return;
      // A listener costs the instance a whisper run for every piece it
      // reads. One that takes SLOW over a piece holds a core for as long as
      // the page is open, and the name is minutes old when it lands: the
      // switch goes off after two of them, which the first call of a cold
      // model is not.
      dragging = Date.now() - went > SLOW ? dragging + 1 : 0;
      if (dragging > 1) {
        switched(false);
        dress("This instance transcribes too slowly to listen for a name");
        return;
      }
      if (words) woke(words, 0, to);
      else shed(to);
    });
  }

  // streaming starts and stops the listener's reading of pieces. Nothing
  // else posts while a microphone is open.
  function streaming(on) {
    if (posting) window.clearInterval(posting);
    posting = 0;
    if (on) posting = window.setInterval(slice, WAKE);
  }

  // ------------------------------------------------------------------ wake

  // callers are the users a name may start a recording for: whoever the
  // picker lists, and the reader alone where there is no picker. A name
  // under WORD letters is left out: "ed" or "al" is a word of a sentence as
  // often as it is a name, and every one of those would open a microphone.
  function callers() {
    var out = [];
    var add = function (value, word) {
      word = String(word || "").toLowerCase().replace(/[^a-z0-9]+/g, " ").trim();
      if (word.length >= WORD) out.push({ value: value, word: word });
    };
    if (agent && canAgent) {
      Array.prototype.forEach.call(agent.options, function (option) {
        add(option.value, option.value || option.textContent.replace(/\(you\)/i, ""));
      });
      return out;
    }
    add("", document.body.dataset.me || "");
    return out;
  }

  // named returns the user a piece of listening names and what followed the
  // name, or null for a piece that names nobody. The first name said wins,
  // and "hey" or "ok" before it is a word like any other.
  function named(words) {
    var flat = " " + String(words).toLowerCase().replace(/[^a-z0-9]+/g, " ").trim() + " ";
    var hit = null;
    callers().forEach(function (one) {
      var at = flat.indexOf(" " + one.word + " ");
      if (at < 0 || (hit && at >= hit.at)) return;
      hit = { at: at, value: one.value, rest: flat.slice(at + one.word.length + 2).trim() };
    });
    return hit;
  }

  // shed takes the first count frames off the buffer and moves the posted
  // mark back with them: a listener keeps no audio it has read.
  function shed(count) {
    if (!buffer || count <= 0) return;
    buffer.frames = buffer.frames.slice(count);
    var length = 0;
    buffer.frames.forEach(function (f) { length += f.length; });
    buffer.length = length;
    sent = Math.max(0, sent - count);
    spokeFrom = Math.max(0, spokeFrom - count);
  }

  // forget drops what the listener has read and found no name in, once the
  // room is quiet: a microphone open all morning fills the page otherwise.
  function forget() {
    if (!waking || !buffer || flight || posting) return;
    if (Date.now() - heardAt < HOLD) return;
    shed(buffer.frames.length);
  }

  // woke reads a piece of the listening and reports whether it woke the
  // window: a name in it starts the recording, with the user named picked
  // and what followed the name as the first thing said. A piece that names
  // nobody is dropped where it is read. from and to are the frames it
  // covered, which the device's own recogniser does not count.
  //
  // The recording opens at the sentence the name is in: everything the
  // listener held before that goes, so the clip runs from "miguel, what is
  // the deploy doing" to the dead air and holds nothing of the room before
  // it.
  function woke(words, from, to) {
    var hit = named(words);
    if (!hit) {
      if (to !== undefined) shed(to);
      return false;
    }
    if (to !== undefined) sent = to;
    shed(spokeFrom);
    waking = false;
    freely = true;
    // heardAt stays put: a name read late is dead air that has already run.
    if (server) {
      // The instance reads the whole recording when the dead air ends it,
      // and that recording starts at the name: the words of the piece
      // that woke the window are in that reading already.
      quiet();
      hit.rest = "";
    }
    streaming(false);
    if (canAgent && agent && agent.value !== hit.value) {
      agent.value = hit.value;
      if (overlay.open) wear(agentName());
    }
    // The window opens on the name where the page listens with it shut, so
    // the reader sees what is being recorded and for whom.
    if (!overlay.open) show(true);
    text = hit.rest;
    heard(text, "");
    dress(text || "Recording");
    return true;
  }

  // ear opens the microphone and listens for a name. Nothing it hears is
  // kept: a piece is read, tested for a name and dropped.
  function ear() {
    if (waking || media || starting) return;
    waking = true;
    starting = true;
    heardAt = 0;
    spokeFrom = 0;
    text = "";
    asking().then(function () {
      return listening(true);
    }).then(function () {
      starting = false;
      if (!waking) {
        release();
        return;
      }
      sent = 0;
      // The pieces go to the instance where this browser has no recogniser
      // of its own; where it has, that one reads them.
      if (server && !rec) streaming(true);
      dress();
    }).catch(function (err) {
      starting = false;
      waking = false;
      switched(false);
      refused(err);
    });
  }

  // deaf shuts the listener and drops what it holds.
  function deaf() {
    if (!waking) return;
    waking = false;
    streaming(false);
    quiet();
    release();
    buffer = null;
    sent = 0;
    dress();
  }

  // begin turns a listening microphone into a recording one on a press:
  // everything heard before it is dropped, and silence does not end what a
  // press began.
  function begin() {
    shed(buffer ? buffer.frames.length : 0);
    waking = false;
    freely = false;
    heardAt = Date.now();
    streaming(false);
    // The listener's recogniser goes where the instance transcribes: one
    // transcript is built and not two.
    if (server) quiet();
    dress("Recording");
  }

  // switched turns the listening on or off and remembers which, so hands
  // free is one press ever.
  function switched(on) {
    if (!canAgent) on = false;
    wakeOn = !!on;
    try { window.localStorage.setItem(WAKEKEY, wakeOn ? "1" : ""); } catch (e) { /* no storage here */ }
    if (!wakeOn) deaf();
    paint();
    tend();
  }

  // playing reports whether the window is reading a reply out, which the
  // listener waits out: an answer names users too.
  function playing() {
    if (player && !player.paused && !player.ended) return true;
    return !!(window.speechSynthesis && window.speechSynthesis.speaking);
  }

  // tend keeps the listener where the window wants it: open while the
  // switch is on and nothing else is going on, shut while a
  // recording, a request, a question or a reply is. It ends a recording a
  // name started once the talking stops, which is the press that is not
  // made hands free.
  function tend() {
    if (document.hidden) {
      deaf();
      return;
    }
    if (freely && media && !waking && Date.now() - heardAt > HOLD) {
      stop();
      return;
    }
    var want = wakeOn && !pending && !quizzing && !playing() && (waking || state() === "idle");
    if (want && !waking) ear();
    if (!want && waking) deaf();
    if (waking) forget();
  }

  // ------------------------------------------------------------------ ask

  // PICKS are the components the window answers with a row of options. A
  // bool is the yes or no every other question turns out to be, and it is
  // drawn as the same two options rather than a checkbox.
  var PICKS = { bool: true, choice: true, multi: true };

  var YESNO = [{ value: "yes", label: "Yes" }, { value: "no", label: "No" }];

  // forms reads the form blocks of a reply. The server parses the yaml, so
  // the dialect is declared in one place and the window holds no parser:
  // POST /api/forms answers with what each fence declares, or why it was
  // refused.
  function forms(body) {
    return fetch("/api/forms", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "text/plain", Accept: "application/json" },
      body: body,
    }).then(function (res) { return res.ok ? res.json() : null; })
      .then(function (data) {
        return ((data && data.forms) || []).filter(function (one) { return one.form; });
      }, function () { return []; });
  }

  // visible is the fields the answers so far show, in declaration order. A
  // field names the answer that shows it as when: <key>=<value>, and one
  // whose own when-field is hidden stays hidden. This is form.Visible, which
  // the stepping repeats here because a question answered on the device
  // cannot wait for a round trip to know what to ask next.
  function visible(form, values) {
    var shown = {};
    return (form.fields || []).filter(function (field) {
      if (field.when) {
        var cut = field.when.indexOf("=");
        var key = field.when.slice(0, cut);
        if (!shown[key] || String(values[key] || "").trim() !== field.when.slice(cut + 1)) return false;
      }
      shown[field.key] = true;
      return true;
    });
  }

  // options are what a field offers: its own, or yes and no for a bool.
  function options(field) {
    return field.component === "bool" ? YESNO : (field.options || []);
  }

  // ask opens the question card over the window and draws the first field a
  // reply asked for. Nothing of the recording is touched: a question arrives
  // between recordings, and the orbs keep their formation behind it.
  function ask(form) {
    quizzing = { form: form, values: {}, at: 0 };
    (form.fields || []).forEach(function (field) {
      if (field.default) quizzing.values[field.key] = field.default;
    });
    draw();
  }

  // draw writes the field the card is on, its options and what the buttons
  // say: Submit answers the last question and sends, Next moves on.
  function draw() {
    if (!quizzing) return;
    var list = visible(quizzing.form, quizzing.values);
    if (quizzing.at >= list.length) return done();
    var field = list[quizzing.at];
    var picks = PICKS[field.component];
    quizCount.textContent = list.length > 1 ? (quizzing.at + 1) + " of " + list.length : "";
    quizAsk.textContent = field.label || field.key;
    quizHelp.textContent = field.help || "";
    quizHelp.hidden = !field.help;
    quizPicks.textContent = "";
    if (picks) options(field).forEach(function (option) { quizPicks.appendChild(pick(field, option)); });
    else quizPicks.appendChild(typed(field));
    quizSubmit.textContent = quizzing.at + 1 < list.length ? "Next" : "Submit";
    quiz.hidden = false;
    acts.hidden = true;
    stage.disabled = true;
    held(field);
    dress();
  }

  // pick is one option as a button that selects it. A multi keeps every
  // option pressed, a choice keeps one.
  function pick(field, option) {
    var button = document.createElement("button");
    button.type = "button";
    button.className = "voice-pick";
    button.dataset.value = option.value;
    button.setAttribute("aria-pressed", "false");
    button.textContent = option.label || option.value;
    button.addEventListener("click", function () {
      if (field.component === "multi") {
        var set = String(quizzing.values[field.key] || "").split(",").filter(Boolean);
        var at = set.indexOf(option.value);
        if (at < 0) set.push(option.value);
        else set.splice(at, 1);
        quizzing.values[field.key] = set.join(",");
      } else {
        quizzing.values[field.key] = quizzing.values[field.key] === option.value ? "" : option.value;
      }
      held(field);
    });
    return button;
  }

  // typed is the input a field that offers no options takes, which a
  // requirement written out rather than chosen needs.
  function typed(field) {
    var input = document.createElement(field.component === "textarea" ? "textarea" : "input");
    input.className = "voice-typed";
    if (field.component !== "textarea") input.type = field.component === "number" ? "number" : "text";
    else input.rows = 3;
    input.value = quizzing.values[field.key] || "";
    input.placeholder = field.placeholder || "";
    input.setAttribute("aria-label", field.label || field.key);
    input.addEventListener("input", function () {
      quizzing.values[field.key] = input.value;
      held(field);
    });
    return input;
  }

  // held marks what is selected and refuses an empty answer to a required
  // field, so Submit is pressed only once there is something to send.
  function held(field) {
    var given = String(quizzing.values[field.key] || "");
    var set = given.split(",").filter(Boolean);
    quizPicks.querySelectorAll(".voice-pick").forEach(function (button) {
      var on = field.component === "multi"
        ? set.indexOf(button.dataset.value) >= 0
        : button.dataset.value === given;
      button.setAttribute("aria-pressed", on ? "true" : "false");
      button.classList.toggle("on", on);
    });
    quizSubmit.disabled = !!field.required && !given.trim();
  }

  // step takes the answer and moves on, or sends once the last field is
  // answered. A hidden field never asked keeps its default.
  function step() {
    if (!quizzing) return;
    quizzing.at++;
    draw();
  }

  // done sends the answers back into the thread and closes the card. The
  // form's prompt is what goes, with every placeholder filled in; a form
  // that declares none sends the answers as lines, which is what a
  // questionnaire collecting requirements wants read back to it.
  function done() {
    var form = quizzing.form;
    var values = quizzing.values;
    shut();
    var body = (form.submit && form.submit.prompt)
      ? form.submit.prompt.replace(/\{\{([^{}]*)\}\}/g, function (_, key) { return values[key.trim()] || ""; })
      : lines(form, values);
    if (!body.trim()) return;
    asked(body, "");
  }

  // lines is every answered field as "label: value", the reply to a form
  // that names no prompt of its own.
  function lines(form, values) {
    return (form.fields || []).filter(function (field) {
      return String(values[field.key] || "").trim() !== "";
    }).map(function (field) {
      return (field.label || field.key) + ": " + values[field.key];
    }).join("\n");
  }

  // drop the card and tell the thread the questions were left, so a session
  // waiting on an answer is not waiting on one that never comes.
  function quit() {
    if (!quizzing) return;
    shut();
    asked("I cancelled the questions.", "");
  }

  // shut closes the card and gives the window back its own buttons.
  function shut() {
    quizzing = null;
    quiz.hidden = true;
    quizPicks.textContent = "";
    acts.hidden = false;
    stage.disabled = false;
    dress();
  }

  // ------------------------------------------------------------------ flow

  // ------------------------------------------------------------- avatar

  // The window draws one avatar at a time, the one of the user it calls.
  // An avatar is a theme asset, voice/avatars/<name>.js beside this file,
  // which sets window.voiceAvatar to an object with start, stop and the two
  // optional hooks level and tap. The canvas carries the window's state as
  // data-state, so an avatar reads what it is drawing without a call.
  //
  // A theme asset and not a file of the artifact tree: this runs as a page
  // script with the reader's session, and the tree takes artifact/edit from
  // anybody, a run of a job among them.
  //
  // docs/guide/voice.md holds the contract and what an avatar may do with
  // the canvas.
  var AVATARS = TAP ? new URL("avatars/", TAP).href : "";
  var dressed = {};
  var worn = null;

  // agentName is the user the window calls, "" for the reader themselves.
  function agentName() {
    return agent && agent.value ? agent.value : "";
  }

  // loud hands the microphone's level to the avatar, 0 to 1.
  function loud(level) {
    if (inline) inline.style.setProperty("--vu", Math.round(level * 100) + "%");
    if (worn && worn.level) worn.level(level);
  }

  // bare stops the avatar on the canvas and clears it.
  function bare() {
    if (worn && worn.stop) worn.stop();
    worn = null;
    var out = avatar.getContext && avatar.getContext("2d");
    if (out) out.clearRect(0, 0, avatar.width, avatar.height);
  }

  // wear puts the avatar of a user on the canvas, the built-in orbs where
  // the user has none, and draws the state at once.
  function wear(name) {
    avatar.dataset.user = name;
    look(name, function (found) {
      // A second switch while this one loaded wins.
      if (avatar.dataset.user !== name || !overlay.open) return;
      bare();
      worn = found;
      if (worn && worn.start) worn.start(avatar);
      shape();
    });
  }

  // look answers the avatar of a user, loading the file once and keeping
  // whatever it registered. A file that is not there, or that registers
  // nothing, leaves the user with the built-in orbs.
  function look(name, then) {
    if (dressed[name]) return then(dressed[name]);
    // A name is a file name here: one that is not a word of the theme's own
    // naming reads as no avatar at all.
    if (!name || !AVATARS || !/^[a-zA-Z0-9_-]+$/.test(name)) {
      dressed[name] = window.voiceOrbs;
      return then(dressed[name]);
    }
    var script = document.createElement("script");
    var done = function (found) {
      script.remove();
      window.voiceAvatar = null;
      dressed[name] = found || window.voiceOrbs;
      then(dressed[name]);
    };
    script.src = AVATARS + name + ".js" + TAP.replace(/^[^?]*/, "");
    script.onload = function () { done(window.voiceAvatar); };
    script.onerror = function () { done(null); };
    document.head.appendChild(script);
  }

  // target picks where send puts the words: the terminal, a chat, a reply, the board note, Claude, or the artifacts.
  function target() {
    if (window.taskUI.attached()) return { kind: "run", say: "Sends to the run" };
    if (replyTo) return { kind: replyChannel === "chat" ? "chat" : "note", say: "Replies in the thread" };
    if (chatThread) return { kind: "chat", say: "Sends to the conversation" };
    if (chatWith) return { kind: "chat", say: "Sends to " + chatWith };
    if (canNote && (!canAgent || !document.getElementById("header-prompt"))) {
      return { kind: "note", say: "Records your note" };
    }
    if (canAgent && document.getElementById("header-prompt")) {
      return { kind: "prompt", say: "Asks Claude, and reads the answer out" };
    }
    return { kind: "keep", say: "Keeps the recording in the artifacts" };
  }

  // show opens and closes the window. showModal puts it in the top layer, so
  // it draws over a run window, which is a modal dialog of its own. The
  // avatar draws only while the window is open: nothing of it is seen after.
  function show(on) {
    if (on) {
      if (!overlay.open) overlay.showModal();
      wear(agentName());
      return;
    }
    said.textContent = "";
    where.textContent = "";
    bare();
    if (overlay.open) overlay.close();
  }

  // state is the window's one source of truth: idle, recording or paused. A
  // press counts as recording while the microphone opens, so the window
  // answers the press and not the device.
  function state() {
    if (waking) return "listening";
    if (media || starting) return "recording";
    return buffer || text ? "paused" : "idle";
  }

  // FLIGHT is the formation each step of a run puts the orbs into, keyed by
  // the word the window writes beside the counter.
  var FLIGHT = {
    Asking: "thinking",
    Transcribing: "transcribing",
    Thinking: "thinking",
    Speaking: "speaking",
    Answered: "answered",
    Working: "thinking",
  };

  // mood is the one name for what the window is doing, which the avatar
  // draws: recording, transcribing, thinking, speaking, answered, failed,
  // paused or idle. Every path the window can be on ends here: a press, a
  // step of the run, an answer, a failure.
  function mood() {
    var now = state();
    if (now === "recording") return "recording";
    if (now === "listening") return "listening";
    if (transcribing) return "transcribing";
    if (pending) return FLIGHT[doing] || "thinking";
    if (answer || reply) return "answered";
    if (failed) return "failed";
    if (now === "paused" || buffer) return "paused";
    return "idle";
  }

  // shape writes the mood where the avatar reads it: the canvas carries it
  // as data-state, which is what an avatar of a user's own reads, and the
  // built-in orbs take it as a call.
  function shape() {
    var name = mood();
    avatar.dataset.state = name;
    if (worn && worn.mood) worn.mood(name);
  }

  // uiState is the state the action map is looked up by, which is not the
  // avatar's mood: a saved note and an answer are both idle to the microphone.
  function uiState() {
    if (quizzing) return "question";
    var now = state();
    if (now === "recording") return "recording";
    if (now === "listening") return "listening";
    if (transcribing || pending) return "saving";
    if (saved) return "saved";
    if (failed) return "failed";
    if (answer || reply) return "answered";
    if (now === "paused" || buffer) return "paused";
    return "idle";
  }

  /** viewOf is one state's entry in orb.json, or null before the file lands. */
  function viewOf(name) {
    return ORB && ORB.states && ORB.states[name] ? ORB.states[name] : null;
  }

  /** applyAction puts one orb.json action's title, icon, class and state on its button. */
  function applyAction(el, action) {
    if (!el) return;
    if (!action) {
      el.hidden = true;
      return;
    }
    el.hidden = false;
    if (action.title) {
      el.title = action.title;
      el.setAttribute("aria-label", action.aria || action.title);
    }
    if (action.icon) {
      setIcon(el, action.icon);
    }
    if (action.class) el.className = action.class;
    el.disabled = !!action.disabled;
    if (action.pressed !== undefined) el.setAttribute("aria-pressed", action.pressed ? "true" : "false");
  }

  /** applyView puts the two actions of a state on the stage and the back button. */
  function applyView(view) {
    if (!view) return;
    var actions = view.actions || [];
    applyAction(stage, actions[0]);
    applyAction(discardBtn, actions[1]);
  }

  /** act runs the action orb.json names for a button. */
  function act(name) {
    if (name === "record") record();
    else if (name === "begin") begin();
    else if (name === "stop") stop();
    else if (name === "send") send();
    else if (name === "back") back();
  }

  // loadOrb reads the action map; a failed read leaves the template's buttons.
  function loadOrb() {
    if (!ORB_URL) return;
    fetch(ORB_URL, { credentials: "same-origin", headers: { Accept: "application/json" } })
      .then(function (res) { return res.ok ? res.json() : null; })
      .then(function (config) {
        if (!config || !config.states) return;
        ORB = config;
        paint();
        dress();
      })
      .catch(function () {});
  }

  // dress writes the state onto the window and says what the orb will do.
  function dress(note) {
    var now = state();
    var view = uiState();
    overlay.dataset.state = view;
    // The corner orb says the page is listening, which is the only sign of
    // it while the window is shut.
    orb.classList.toggle(ORB && ORB.orb ? (ORB.orb.listeningClass || "listening") : "listening", waking);
    orb.title = ORB && ORB.orb
      ? (waking ? (ORB.orb.listeningTitle || ORB.orb.title) : ORB.orb.title)
      : orbTitle();
    orb.setAttribute("aria-label", orb.title);
    applyView(viewOf(view));
    if (!viewOf(view)) {
      // The template's own buttons hold the window until orb.json lands. A
      // question card takes the stage's place there too.
      var open = view !== "question";
      stage.hidden = !open;
      discardBtn.hidden = !open;
      if (open) {
        stage.title = now === "recording" ? "Stop and save" : (now === "paused" ? "Send" : "Record");
        stage.setAttribute("aria-label", stage.title);
        stage.setAttribute("aria-pressed", now === "recording" ? "true" : "false");
        stage.disabled = false;
        var discarding = now === "recording" || now === "paused";
        setIcon(discardBtn, discarding ? "trash" : "back");
        discardBtn.title = discarding ? "Discard recording" : "Back";
        discardBtn.setAttribute("aria-label", discardBtn.title);
        discardBtn.classList.toggle("shut", !discarding);
      }
    }
    shape();
    // A question in flight owns the line; the state does not take it back.
    if (!pending) {
      if (view === "question") where.textContent = "Answer the question";
      else if (now === "listening") where.textContent = "Say a name to start";
      else if (status) where.textContent = status;
      else if (viewOf(view) && viewOf(view).status) where.textContent = viewOf(view).status;
      else if (now === "idle") where.textContent = "";
      else where.textContent = target().say;
    }
    if (note !== undefined) {
      said.textContent = note;
      return;
    }
    if (now === "idle" && !pending && !answer) said.textContent = "";
    if (now === "paused" && !text) said.textContent = "Paused";
  }

  function heard(final, partial) {
    said.textContent = final;
    if (!partial) return;
    var span = document.createElement("span");
    span.className = "voice-partial";
    span.textContent = (final ? " " : "") + partial;
    said.appendChild(span);
  }

  // endSession ends the last conversation: the next window is a new one.
  function endSession() {
    if (quizzing) shut();
    clear();
    hush();
    deaf();
    thread = "";
    chatThread = false;
    chatWith = "";
    replyTo = "";
    replyChannel = "";
    draftTo = null;
    stamp = "";
    played = 0;
    holding = "";
    holdingAt = 0;
    holdingChat = null;
    said.textContent = "";
    where.textContent = "";
    if (chat) chat.value = "";
    if (player) player.pause();
  }

  // open shows the window with nothing recording; the orb starts it, and
  // so does a name once the switch is on.
  function open() {
    endSession();
    show(true);
    dress();
    // Whether the instance transcribes decides whether a name can be heard,
    // and the switch that says so is drawn with the window.
    asking().then(function () {
      paint();
      tend();
    });
  }

  // record starts or resumes capture into the same buffer. install() is the
  // first call it makes, because fetching a downloadable language is refused
  // unless it is handling the user's gesture.
  function record() {
    if (starting || media || transcribing) return;
    saved = false;
    status = "";
    failed = false;
    answer = "";
    reply = "";
    starting = true;
    freely = false;
    heardAt = Date.now();
    dress(text || "Recording");
    asking().then(function () {
      var SR = window.SpeechRecognition;
      return !server && ready && install && SR.install
        ? SR.install({ langs: [lang], processLocally: true }).then(function () { install = false; })
        : undefined;
    }).then(listening).then(function () {
      starting = false;
      dress(text || undefined);
    }).catch(function (err) {
      starting = false;
      if (inline) {
        var button = inline;
        inline = null;
        draftTo = null;
        button.classList.remove("recording");
        if (window.taskUI.toast) window.taskUI.toast("The microphone did not open: " + err.message, "bad");
        return;
      }
      refused(err);
    });
  }

  // pause closes the microphone and keeps everything heard and captured. It
  // sends nothing: a fault and a page sent to the background come through
  // here, and the orb's own press ends in stop.
  function pause() {
    starting = false;
    waking = false;
    streaming(false);
    quiet();
    release();
    dress();
  }

  // quiet shuts the device's recogniser, wherever a path ends with it open.
  function quiet() {
    if (!rec) return;
    rec.onresult = null;
    rec.onerror = null;
    try { rec.stop(); } catch (e) { /* already stopped */ }
    rec = null;
  }

  // stop ends the recording the way the reader means it to end: the
  // microphone closes, the whole of it is transcribed in one call, and the
  // words go wherever send puts them. Pressing the orb and pressing send
  // during a recording are the same act, and so is the dead air after one
  // a name started.
  function stop() {
    if (transcribing || state() === "idle" || waking) return;
    var mine = gen;
    transcribing = true;
    starting = false;
    quiet();
    release();
    dress();
    if (draftTo) {
      var waiting = draftTo;
      var button = inline;
      var clip = wav();
      draftTo = null;
      inline = null;
      if (button) button.classList.remove("recording");
      transcribing = false;
      stopped();
      if (!clip) {
        waiting({ text: text || "", audio: "" });
        trash();
        return;
      }
      draftPost(clip).then(function (res) {
        waiting({ text: res.text || text || "", audio: res.audio || "" });
        trash();
      }).catch(function () {
        return clipPost(clip).then(function (res) {
          waiting({ text: text || "", audio: (res && res.audio) || "" });
          trash();
        });
      });
      return;
    }
    // The counter runs while the recording is being read: on a machine
    // where the model costs more than the clip this is the wait, and a
    // line that does not move reads as stuck.
    if (server) ticking("Transcribing");
    reading().then(function () {
      if (mine !== gen) {
        transcribing = false;
        return;
      }
      transcribing = false;
      stopped();
      heard(text, "");
      send();
    });
  }

  // listening opens the recogniser and the microphone, and returns once both
  // are running or the microphone alone where there is no recogniser.
  //
  // The recogniser opens its own microphone and is what dictation is; the
  // analyser and the worklet are a second consumer of the same device, so
  // they come after and are allowed to fail.
  function listening(wake) {
    var SR = window.SpeechRecognition;
    // A listener takes this browser's own recogniser wherever there is
    // one, whoever transcribes a recording: it reads every piece for
    // nothing, where the instance runs whisper over each of them.
    // The refusal is thrown on: a caller that swallowed it here would run its
    // own then and write the state over the reason.
    if (!ready || (server && !wake)) {
      return listen().then(function () {
        if (!media || !media.node) throw new Error("this browser cannot record");
      });
    }
    rec = new SR();
    rec.lang = lang;
    rec.continuous = true;
    rec.interimResults = true;
    rec.processLocally = true;
    rec.onresult = function (event) {
      var partial = "";
      var done = "";
      for (var i = event.resultIndex; i < event.results.length; i++) {
        var r = event.results[i];
        if (!r.isFinal) partial += r[0].transcript;
        else if (waking) done += " " + r[0].transcript;
        else text += (text ? " " : "") + r[0].transcript.trim();
      }
      // A listener reads a finished phrase and nothing else: the interim
      // result of the same words would wake the window twice.
      if (waking) {
        if (done.trim()) woke(done);
        return;
      }
      heard(text, partial.trim());
    };
    rec.onerror = function (event) {
      // A listener whose recogniser refuses hands the pieces to the
      // instance, and says so where there is no instance to hand them to.
      if (waking) {
        ready = false;
        quiet();
        if (server) {
          streaming(true);
          return;
        }
        switched(false);
        dress("This browser cannot listen for a name: " + event.error);
        return;
      }
      fault(event.error === "not-allowed"
        ? "The microphone was refused. Allow it for this site and press again."
        : "Dictation stopped: " + event.error);
    };
    rec.start();
    return listen().catch(function (err) {
      console.info("voice: no level and no recording", err);
    });
  }

  // refused reports a microphone the browser or the reader would not open.
  function refused(err) {
    fault(err && err.name === "NotAllowedError"
      ? "The microphone was refused. Allow it for this site and press again."
      : "Dictation could not start: " + (err && err.message ? err.message : err));
  }

  // fault pauses and leaves the window open with the reason in it, because
  // closing on its own would take the message with it.
  function fault(why) {
    pause();
    dress(why);
  }

  // label returns a thread's state as a line, capitalised as the window reads.
  function label(word) {
    var say = String(word || "Working");
    return say.charAt(0).toUpperCase() + say.slice(1);
  }

  // ----------------------------------------------------------------- clock

  // span is a number of seconds as the window writes it.
  function span(secs) {
    if (secs < 60) return secs + "s";
    return Math.floor(secs / 60) + "m" + ("0" + (secs % 60)).slice(-2) + "s";
  }

  // aged is the whole seconds between a stamp and now.
  function aged(at) {
    return Math.round((Date.now() - at) / 1000);
  }

  // mark closes the step the counter sits beside, keeping how long that step
  // took, and starts the counter on the next one.
  function mark(next) {
    if (doing && since) marks.push(doing + " " + span(aged(since)));
    doing = next;
    since = Date.now();
  }

  // tell writes the step, how long it has been going, and the total since the
  // act began. A transcription on a busy machine takes a minute, and a line
  // that does not move reads as stuck; the step's own seconds say nothing
  // about the wait so far, which is the number a reader is counting.
  function tell(now) {
    if (now !== undefined) {
      if (now !== doing) mark(now);
      shape();
    }
    var line = doing + " · " + span(aged(since));
    if (marks.length) line += " · " + span(aged(began));
    where.textContent = line;
  }

  // ticking starts the counter beside a step, and the first step of an act
  // starts the total: a reader waits out every step of it, where the one on
  // screen is a fraction of the wait.
  function ticking(now) {
    if (!began) {
      began = Date.now();
      marks = [];
    }
    if (clock) window.clearInterval(clock);
    clock = window.setInterval(function () { tell(); }, 1000);
    tell(now);
  }

  // ended stops the counter and leaves the total on the line, with every step
  // of the act in the console: a reply that took two minutes is a question
  // about which step took them.
  function ended(word) {
    if (!began) {
      stopped();
      where.textContent = word;
      return;
    }
    mark("");
    var total = span(aged(began));
    stopped();
    where.textContent = word + " · " + total;
    console.info("voice: " + word.toLowerCase() + " in " + total + " · " + marks.join(", "));
    began = 0;
  }

  function stopped() {
    if (clock) window.clearInterval(clock);
    clock = 0;
  }

  // ------------------------------------------------------------------ flow

  // asked puts something to the session: the first thing opens the thread
  // with BRIEF, every later one is a reply in it, so Claude reads the whole
  // conversation and keeps the tools it ran the last thing with.
  function asked(words, clip) {
    if (!window.taskUI.ask) {
      var box = document.getElementById("header-prompt");
      if (box) {
        box.value = box.value ? box.value + " " + words : words;
        box.dispatchEvent(new Event("input", { bubbles: true }));
      }
      return;
    }
    var mine = ++gen;
    answer = "";
    reply = "";
    saved = false;
    status = "";
    // A reply held back by a recording is answered by this one: the thread
    // keeps it, and the window moves on with what was just said.
    holding = "";
    holdingAt = 0;
    pending = true;
    failed = false;
    said.textContent = "";
    ticking(clip && !words ? STAGES[0] : "Asking");
    dress();
    var body = words;
    if (clip && !words) body = HEARD.replace("<clip>", clip);
    else if (clip) body = words + "\n\n" + KEPT.replace("<clip>", clip);
    if (!thread) {
      stamp = clip || "voice/" + new Date().toISOString().replace(/[:.]/g, "-").replace("Z", "");
      body = body + "\n\n" + BRIEF.replace("<base>", stamp);
    }
    window.taskUI.ask(body, function (update) {
      if (mine !== gen) return;
      if (update.thread) {
        thread = update.thread;
        follow();
        return;
      }
      if (update.state === "answered") {
        landed(update.body, played + 1);
        return;
      }
      if (update.state === "failed") {
        fell(new Error(update.text && update.text !== "failed" ? update.text : "The request failed"));
        return;
      }
      if (update.state === "done") return;
      tell(label(update.text || update.state));
    }, thread, agentName(), { audio: clip ? clip + ".wav" : "", spoken: words }, agentName());
  }

  // noted leaves a spoken note on the board when no agent answers, and shows
  // the transcript with the status that it was saved.
  function noted(words, clip) {
    var mine = ++gen;
    var opened = !thread;
    pending = true;
    failed = false;
    saved = false;
    answer = "";
    reply = "";
    status = "";
    holding = "";
    holdingAt = 0;
    said.textContent = words;
    ticking("Saving");
    dress();
    fetch("/api/voice/note", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({
        parent_id: thread,
        spoken: words,
        audio: clip ? clip + ".wav" : "",
      }),
    }).then(function (res) {
      return res.json().then(function (data) {
        return { ok: res.ok, status: res.status, data: data || {} };
      }, function () {
        return { ok: false, status: res.status, data: {} };
      });
    }).then(function (res) {
      if (mine !== gen) return;
      if (!res.ok) {
        if (res.status === 404) thread = "";
        throw new Error((res.data && res.data.error) || ("HTTP " + res.status));
      }
      var note = res.data || {};
      var audio = note.audio_path || (clip ? clip + ".wav" : "");
      thread = note.parent_id || note.id || thread;
      stamp = audio.replace(/\.wav$/, "");
      pending = false;
      failed = false;
      saved = true;
      answer = words || "Recording saved";
      reply = "";
      status = (words ? "Transcript saved" : "Recording saved") + (opened && thread ? " · thread created" : "");
      said.textContent = answer;
      ended("Saved");
      dress();
    }).catch(function (err) {
      if (mine !== gen) return;
      fell(err, "The note was not saved");
    });
  }

  // chatted sends a private message to a user, or replies in the chat thread on screen.
  function chatted(words, clip) {
    var mine = ++gen;
    var opened = !thread;
    var parent = replyTo || (chatThread ? thread : "");
    var to = parent ? "" : chatWith;
    var audio = clip ? clip + ".wav" : "";
    pending = true;
    failed = false;
    saved = false;
    answer = "";
    reply = "";
    status = "";
    holding = "";
    holdingAt = 0;
    said.textContent = words;
    ticking("Sending");
    dress();
    var body = { parent_id: parent, body: words, spoken: words, audio: audio };
    if (to) body.to = to;
    fetch("/api/threads", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(body),
    }).then(function (res) {
      return res.json().then(function (data) {
        return { ok: res.ok, status: res.status, data: data || {} };
      }, function () {
        return { ok: false, status: res.status, data: {} };
      });
    }).then(function (res) {
      if (mine !== gen) return;
      if (!res.ok) {
        if (res.status === 404) replyTo = "";
        throw new Error((res.data && res.data.error) || ("HTTP " + res.status));
      }
      var note = res.data || {};
      chatThread = true;
      replyTo = "";
      thread = note.parent_id || note.id || thread;
      if (to) chatWith = to;
      stamp = (note.audio_path || audio).replace(/\.wav$/, "");
      pending = false;
      failed = false;
      saved = true;
      answer = words || "Message sent";
      reply = "";
      status = "Message sent" + (opened && thread ? " · thread created" : "");
      said.textContent = answer;
      ended("Sent");
      dress();
      markRead(thread);
      follow();
    }).catch(function (err) {
      if (mine !== gen) return;
      fell(err, "The message was not sent");
    });
  }

  // chatAudio is the route a chat message's recording plays from, for its participants alone.
  function chatAudio(id) {
    return "/api/threads/messages/" + encodeURIComponent(id) + "/audio";
  }

  // markRead clears a chat thread's unread count and refreshes the bell.
  function markRead(id) {
    if (!id) return;
    fetch("/api/threads/" + encodeURIComponent(id) + "/read", {
      method: "POST",
      credentials: "same-origin",
      headers: { Accept: "application/json" },
    }).then(function () {
      if (window.taskUI.bell) window.taskUI.bell.refresh();
    }, function () {});
  }

  // landedChat shows a chat message the window has not heard, and plays its recording.
  function landedChat(note) {
    // A message that lands while the microphone is open waits, as a reply
    // does: it does not play over the recording.
    if ((media || starting) && !waking) {
      holdingChat = note;
      return;
    }
    deaf();
    var words = note.spoken || note.body || "";
    answer = words;
    reply = note.audio_path ? chatAudio(note.id) : "";
    saved = false;
    status = "Message with " + (chatWith || "someone");
    pending = false;
    failed = false;
    said.textContent = words.slice(0, 400);
    ended("Message");
    dress();
    if (reply) play();
  }

  // openThread opens a chat thread from a notification and shows its last message.
  function openThread(id) {
    if (!id) return;
    endSession();
    chatThread = true;
    thread = id;
    show(true);
    dress();
    fetch("/api/threads/" + encodeURIComponent(id), { credentials: "same-origin" })
      .then(function (res) { return res.ok ? res.json() : null; })
      .then(function (data) {
        if (!data || !data.thread) return;
        chatWith = data.with || "";
        if (chat && chatWith) chat.value = chatWith;
        var messages = data.messages || [];
        if (messages.length) landedChat(messages[messages.length - 1]);
        markRead(id);
        follow();
        shape();
      })
      .catch(function () {});
  }

  // replyIn opens the window on a reply to a thread, from the thread's microphone.
  function replyIn(parent, channel) {
    if (!parent) return;
    open();
    thread = parent;
    chatThread = channel === "chat";
    replyTo = parent;
    replyChannel = chatThread ? "chat" : "notes";
    record();
  }

  // draft records a prompt for a composer: with a button it records in place and drives that
  // button's level, and the words and the clip come back once the recording ends.
  function draft(callback, button) {
    if (!canRecord) return;
    if (button && inline === button) {
      stop();
      return;
    }
    if (button) {
      inline = button;
      button.classList.add("recording");
      draftTo = callback;
      record();
      return;
    }
    open();
    draftTo = callback;
    record();
  }

  // follow watches the thread for as long as the window is open, so a reply
  // Claude writes after the work it started finishes reaches the window on
  // its own. It is one stream for the session.
  function follow() {
    if (source || !window.EventSource || !thread) return;
    source = new EventSource("/api/sse/notes");
    source.addEventListener("note", function (event) {
      var note = {};
      try { note = JSON.parse(event.data); } catch (e) { return; }
      if (note.channel === "chat") {
        if (!chatThread || (note.id !== thread && note.parent_id !== thread)) return;
        if (note.user_id === document.body.dataset.me) return;
        landedChat(note);
        markRead(thread);
        return;
      }
      if (note.id !== thread && note.parent_id !== thread) return;
      if (note.state === "working" || note.state === "open") {
        if (!answer) tell(STAGES[1]);
        return;
      }
      pull();
    });
  }

  // hush drops the stream, for a window that closed or a session that ended.
  function hush() {
    if (source) source.close();
    source = null;
  }

  // pull reads the thread and takes the newest reply it has not played yet.
  // A reply that arrives with no state change still lands through it.
  function pull() {
    if (chatThread) return Promise.resolve();
    var mine = gen;
    var place = window.taskUI.place ? window.taskUI.place() : null;
    if (!place) return Promise.resolve();
    var url = place.run
      ? "/api/prompts?limit=20&run=" + encodeURIComponent(place.run)
      : "/api/prompts?limit=20&folder=" + encodeURIComponent(place.folder) +
        (place.dir ? "&dir=" + encodeURIComponent(place.dir) : "");
    return fetch(url, { credentials: "same-origin" })
      .then(function (res) { return res.ok ? res.json() : null; })
      .then(function (data) {
        if (mine !== gen) return;
        var mineThread = ((data && data.notes) || []).filter(function (n) { return n.id === thread; })[0];
        if (!mineThread) return;
        var answers = (mineThread.replies || []).filter(function (note) {
          return note.user_name !== mineThread.user_name;
        });
        if (answers.length <= played) return;
        landed(answers[answers.length - 1].body, answers.length);
      })
      .catch(function () {});
  }

  // landed shows a reply and waits for the audio of it. The count in the name
  // is how many answers the thread holds, which is what BRIEF tells Claude to
  // count; the window writes no file and only reads.
  //
  // A reply that holds a form block asks something: the card opens over the
  // window with the first question on it, and the answers go back as the
  // next thing said. The words are still read out, so the question is heard
  // as well as read.
  // n is which answer of the thread this is, counted from one. A caller that
  // knows the count passes it; the watcher's stream carries one reply and
  // counts the one after what the window has played.
  function landed(body, n) {
    var mine = gen;
    var words = plain(body);
    if (!words || words === answer) {
      if (n > 0) played = Math.max(played, n);
      return;
    }
    // Nothing is fed forward while the microphone is open: a reply that
    // lands mid sentence waits, so it neither plays into the recording nor
    // takes the window with a question. The newest is the one kept, and
    // the thread holds every one of them whatever the window shows.
    if ((media || starting) && !waking) {
      holding = body;
      holdingAt = n;
      return;
    }
    // A reply is read out loud: the listener shuts, so an answer naming a
    // user does not wake the window on it.
    deaf();
    pending = false;
    saved = false;
    status = "";
    answer = words;
    said.textContent = answer.slice(0, 400);
    played = n > 0 ? n : Math.max(played, 1);
    dress();
    tell(STAGES[2]);
    audio(mine, stamp + "." + played, 0);
    if (body.indexOf("```ask") < 0) return;
    forms(body).then(function (found) {
      if (mine !== gen || !found.length || quizzing) return;
      ask(found[0].form);
    });
  }

  // flush plays a reply a recording held back, once the microphone is shut
  // and nothing newer is out. A reply talked over goes to the thread and
  // the conversation moves on.
  function flush() {
    if (media || starting) return;
    if (holdingChat) {
      var note = holdingChat;
      holdingChat = null;
      if (!pending) landedChat(note);
      return;
    }
    if (!holding || pending) return;
    var body = holding;
    var at = holdingAt;
    holding = "";
    holdingAt = 0;
    landed(body, at);
  }

  // audio waits for the wav of a reply and plays it, and reads the words out
  // on this device when none arrives. It asks often at first, for a reply
  // already spoken, then every few seconds while piper works.
  function audio(mine, at, tries) {
    if (mine !== gen || failed) return;
    if (tries > TRIES) {
      ended("Answered");
      speak(answer);
      return;
    }
    read(at + ".reply.wav").then(function (data) {
      if (mine !== gen || failed) return;
      if (!data) {
        window.setTimeout(function () { audio(mine, at, tries + 1); }, tries < 10 ? 500 : 3000);
        return;
      }
      reply = file(at + ".reply.wav") + "?raw";
      ended("Answered");
      shape();
      play();
    });
  }

  // fell leaves the reason in the window and in a toast, and drops a reply that was only the run's failure.
  function fell(err, what) {
    var why = (err && err.message) || String(err);
    pending = false;
    failed = true;
    saved = false;
    answer = "";
    reply = "";
    status = why;
    said.textContent = "";
    stopped();
    dress();
    say((what || "The recording was kept but not answered") + ": " + why, "bad");
  }

  // play plays the reply the instance synthesised, and reads the words out
  // on this device where it synthesised none.
  function play() {
    if (!reply) {
      speak(answer);
      return;
    }
    if (!player) player = new Audio();
    player.src = reply;
    var started = player.play();
    if (started && started.catch) started.catch(function () { speak(answer); });
  }

  // drop lets go of the reply and the words, and retires the watch that
  // would have written them, so nothing draws into a window that moved on.
  function drop() {
    gen++;
    transcribing = false;
    stopped();
    since = 0;
    began = 0;
    marks = [];
    answer = "";
    reply = "";
    saved = false;
    status = "";
    pending = false;
    failed = false;
    doing = "";
    if (player) player.pause();
    if (window.speechSynthesis) window.speechSynthesis.cancel();
  }

  // clear drops the recording, the words and the reply, and leaves the window
  // open on an empty buffer.
  function clear() {
    drop();
    pause();
    buffer = null;
    text = "";
    sent = 0;
    spokeFrom = 0;
    base = "";
    freely = false;
  }

  // trash clears the window, ends the session and closes it. The thread
  // stays on the board: closing the window is leaving the conversation, and
  // the next one starts a new one.
  function trash() {
    shut();
    endSession();
    show(false);
  }

  // back discards the recording on screen and closes the window otherwise.
  function back() {
    if (quizzing) {
      quit();
      return;
    }
    var now = state();
    if (now === "recording" || now === "paused") {
      clear();
      dress();
      flush();
      return;
    }
    trash();
  }

  // send delivers the words, writes the file and leaves the window open on an empty buffer, so the next sentence is one press away.
  function send() {
    if (transcribing || state() === "idle" || waking) return;
    saved = false;
    status = "";
    answer = "";
    reply = "";
    var words = spoken(text);
    var to = target();
    var at = keep(words);
    pause();
    buffer = null;
    text = "";
    sent = 0;
    base = "";
    freely = false;
    dress();
    if (words && to.kind === "run") {
      window.taskUI.paste(spell(words));
      flush();
      at.then(function (kept) {
        say(kept ? "Recording kept in artifacts, under voice/" : "The recording was not kept", kept ? "ok" : "bad");
      });
      return;
    }
    at.then(function (kept) {
      if (!kept && !words) {
        say("The recording was not kept, so there was nothing to send", "bad");
        flush();
        return;
      }
      if (to.kind === "chat") {
        chatted(words, kept);
        return;
      }
      if (to.kind === "note") {
        noted(words, kept);
        return;
      }
      if (to.kind === "keep") {
        if (kept) say("Recording kept in artifacts, under voice/", "ok");
        flush();
        return;
      }
      if (kept) say("Recording kept in artifacts, under voice/", "ok");
      asked(words, kept);
    });
  }

  // say reports through the page's toasts, which is the only report a phone
  // ever sees: the window has closed and nobody opens a console there.
  function say(text, tone) {
    if (window.taskUI.toast) window.taskUI.toast(text, tone);
    else console.info("voice: " + text);
  }

  // ----------------------------------------------------------------- speak

  // localVoice returns a voice this device holds, or null: a network voice
  // would send the reply to a reader elsewhere.
  function localVoice() {
    var all = window.speechSynthesis ? window.speechSynthesis.getVoices() : [];
    var here = all.filter(function (v) { return v.localService; });
    var base = lang.slice(0, 2).toLowerCase();
    return here.filter(function (v) { return (v.lang || "").toLowerCase().indexOf(base) === 0; })[0] || here[0] || null;
  }

  // plain strips the markdown out of a reply, since a reader speaks every
  // backtick and hash out loud.
  function plain(body) {
    return String(body || "")
      .replace(/```[\s\S]*?```/g, " code block ")
      .replace(/`([^`]*)`/g, "$1")
      .replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1")
      .replace(/^[#>\s-]*/gm, "")
      .replace(/[*_~]/g, "")
      .replace(/\s+/g, " ")
      .trim();
  }

  // speak reads a reply aloud.
  function speak(body) {
    answer = plain(body);
    if (!answer || !window.speechSynthesis || !window.SpeechSynthesisUtterance) return;
    var pick = localVoice();
    if (!pick) {
      console.info("voice: no on-device voice, the answer is not read aloud");
      return;
    }
    window.speechSynthesis.cancel();
    var line = new SpeechSynthesisUtterance(answer.slice(0, 1200));
    line.voice = pick;
    line.lang = pick.lang || lang;
    line.rate = 1.02;
    window.speechSynthesis.speak(line);
  }

  // ------------------------------------------------------------------ bind

  // The orb in the corner opens and closes the window; the orb in the middle
  // of it records, pauses and resumes.
  function visit() {
    if (overlay.open) trash();
    else open();
  }

  orb.addEventListener("click", visit);
  if (mic) mic.addEventListener("click", visit);
  // The pick of user is the pick of avatar: the window wears whoever it
  // calls, and the words go to that user's Claude.
  if (agent) agent.addEventListener("change", function () { wear(agentName()); });
  // The pick of a person starts a chat; another person ends the one on screen.
  if (chat) chat.addEventListener("change", function () {
    var picked = chat.value;
    if (thread && picked !== chatWith) {
      hush();
      thread = "";
      chatThread = false;
      replyTo = "";
      replyChannel = "";
      stamp = "";
      played = 0;
      answer = "";
      reply = "";
      saved = false;
      status = "";
      pending = false;
      said.textContent = "";
      where.textContent = "";
    }
    chatWith = picked;
    if (picked) chatThread = false;
    dress();
  });
  window.taskUI.voice = {
    openThread: openThread,
    reply: replyIn,
    draft: draft,
    activeThread: function () { return thread; },
  };
  stage.addEventListener("click", function () {
    if (worn && worn.tap) worn.tap();
    var view = viewOf(uiState());
    var action = view && view.actions ? view.actions[0] : null;
    if (action) act(action.action || "record");
    else if (waking) begin();
    else if (media || starting) stop();
    else record();
  });
  if (wakeBtn) wakeBtn.addEventListener("click", function () { switched(!wakeOn); });
  quizSubmit.addEventListener("click", step);
  quizCancel.addEventListener("click", quit);
  discardBtn.addEventListener("click", function () {
    var view = viewOf(uiState());
    var action = view && view.actions ? view.actions[1] : null;
    act(action ? action.action : "back");
  });

  overlay.addEventListener("cancel", function (event) {
    event.preventDefault();
    trash();
  });
  overlay.addEventListener("close", trash);

  if (dialog) {
    dialog.addEventListener("run-buttons", paint);
    dialog.addEventListener("close", function () { if (overlay.open) trash(); });
  }
  // A page sent to the background stops the microphone: a recording is kept, and what a listener heard goes with the listener.
  document.addEventListener("visibilitychange", function () {
    if (!document.hidden) return;
    if (waking) deaf();
    else if (media) pause();
  });
  try { wakeOn = canAgent && !!window.localStorage.getItem(WAKEKEY); } catch (e) { wakeOn = false; }
  loadOrb();
  probe();
  // The page listens for a name with the window shut as well: the switch
  // is the reader's standing answer, and this is what acts on it.
  if (canRecord) {
    tending = window.setInterval(tend, 1000);
    if (wakeOn) asking().then(tend);
  }
// document.currentScript names this tag only while the file runs, so it is
// read at the call and passed in; a callback would find it null.
})(document.currentScript && document.currentScript.src);

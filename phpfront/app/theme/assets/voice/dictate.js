// dictate records a prompt into a composer: the button starts a capture at
// 16 kHz mono, the clip goes to /api/voice/draft when it ends, and the words
// and the kept clip replace whatever the form holds. There is no window and
// no avatar, only the button the composer draws.
(function () {
	"use strict";

	var self = document.currentScript;
	var MAX_SECONDS = 300;
	var recording = false;
	var starting = false;
	var button = null;
	var done = null;
	var ctx = null;
	var stream = null;
	var node = null;
	var chunks = [];
	var frames = 0;

	function worklet() {
		var base = self && self.src ? self.src.replace(/[^/]*$/, "") : "/assets/theme/voice/";
		return base + "tap.js";
	}

	function supported() {
		return !!(navigator.mediaDevices && navigator.mediaDevices.getUserMedia && window.AudioContext);
	}

	// resample averages each output sample's span of the input, enough for speech.
	function resample(input, from, to) {
		if (from === to || input.length === 0) {
			return input;
		}
		var ratio = from / to;
		var out = new Float32Array(Math.max(1, Math.round(input.length / ratio)));
		for (var i = 0; i < out.length; i++) {
			var start = Math.floor(i * ratio);
			var end = Math.min(input.length, Math.max(start + 1, Math.floor((i + 1) * ratio)));
			var sum = 0;
			for (var j = start; j < end; j++) {
				sum += input[j];
			}
			out[i] = sum / (end - start);
		}
		return out;
	}

	function merge() {
		var total = 0;
		var at = 0;
		chunks.forEach(function (chunk) { total += chunk.length; });
		var out = new Float32Array(total);
		chunks.forEach(function (chunk) {
			out.set(chunk, at);
			at += chunk.length;
		});
		return out;
	}

	// wav writes 16-bit mono PCM with the header a transcriber reads.
	function wav(samples, rate) {
		var buffer = new ArrayBuffer(44 + samples.length * 2);
		var view = new DataView(buffer);
		var text = function (offset, value) {
			for (var i = 0; i < value.length; i++) {
				view.setUint8(offset + i, value.charCodeAt(i));
			}
		};
		text(0, "RIFF");
		view.setUint32(4, 36 + samples.length * 2, true);
		text(8, "WAVE");
		text(12, "fmt ");
		view.setUint32(16, 16, true);
		view.setUint16(20, 1, true);
		view.setUint16(22, 1, true);
		view.setUint32(24, rate, true);
		view.setUint32(28, rate * 2, true);
		view.setUint16(32, 2, true);
		view.setUint16(34, 16, true);
		text(36, "data");
		view.setUint32(40, samples.length * 2, true);
		for (var i = 0, offset = 44; i < samples.length; i++, offset += 2) {
			var sample = Math.max(-1, Math.min(1, samples[i]));
			view.setInt16(offset, sample < 0 ? sample * 0x8000 : sample * 0x7fff, true);
		}
		return new Blob([view], { type: "audio/wav" });
	}

	function release() {
		if (node) {
			node.port.onmessage = null;
			node.disconnect();
			node = null;
		}
		if (ctx) {
			ctx.close().catch(function () {});
			ctx = null;
		}
		if (stream) {
			stream.getTracks().forEach(function (track) { track.stop(); });
			stream = null;
		}
	}

	function idle(label) {
		if (button) {
			button.classList.remove("recording");
			button.disabled = false;
			button.title = label || "Record a prompt and transcribe it";
		}
		button = null;
	}

	// transcribe posts the clip and answers its words and the artifact it kept.
	function transcribe(clip) {
		var headers = { "Content-Type": "audio/wav" };
		return fetch("/api/voice/draft", { method: "POST", headers: headers, body: clip })
			.then(function (response) {
				if (!response.ok) {
					throw new Error("draft failed");
				}
				return response.json();
			})
			.catch(function () {
				return fetch("/api/voice/transcribe", { method: "POST", headers: headers, body: clip })
					.then(function (response) {
						return response.ok ? response.json() : { text: "", audio: "" };
					})
					.catch(function () {
						return { text: "", audio: "" };
					});
			});
	}

	function stop() {
		if (!recording || !ctx) {
			return;
		}
		recording = false;
		var rate = ctx.sampleRate;
		var samples = resample(merge(), rate, 16000);
		var clip = samples.length > 0 ? wav(samples, 16000) : null;
		var callback = done;
		chunks = [];
		frames = 0;
		done = null;
		release();
		if (button) {
			button.classList.remove("recording");
			button.disabled = true;
			button.title = "Transcribing";
		}
		var finish = function (result) {
			idle();
			if (callback) {
				callback(result || { text: "", audio: "" });
			}
		};
		if (!clip) {
			finish({ text: "", audio: "" });
			return;
		}
		transcribe(clip).then(finish, function () { finish({ text: "", audio: "" }); });
	}

	function start(callback, target) {
		if (recording) {
			return;
		}
		if (starting) {
			return;
		}
		if (!supported()) {
			target.title = "This browser cannot record";
			return;
		}
		starting = true;
		button = target;
		done = callback;
		chunks = [];
		frames = 0;
		target.disabled = true;
		target.title = "Starting the microphone";
		navigator.mediaDevices.getUserMedia({ audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true } })
			.then(function (media) {
				stream = media;
				var AC = window.AudioContext || window.webkitAudioContext;
				ctx = new AC();
				var capture = function () {
					var source = ctx.createMediaStreamSource(stream);
					var mute = ctx.createGain();
					mute.gain.value = 0;
					if (ctx.audioWorklet && window.AudioWorkletNode) {
						return ctx.audioWorklet.addModule(worklet()).then(function () {
							node = new AudioWorkletNode(ctx, "tap");
							node.port.onmessage = function (event) {
								chunks.push(event.data);
								frames += event.data.length;
								if (frames > ctx.sampleRate * MAX_SECONDS) {
									stop();
								}
							};
							source.connect(node);
							node.connect(mute);
							mute.connect(ctx.destination);
						});
					}
					node = ctx.createScriptProcessor(4096, 1, 1);
					node.onaudioprocess = function (event) {
						var data = new Float32Array(event.inputBuffer.getChannelData(0));
						chunks.push(data);
						frames += data.length;
						if (frames > ctx.sampleRate * MAX_SECONDS) {
							stop();
						}
					};
					source.connect(node);
					node.connect(mute);
					mute.connect(ctx.destination);
					return Promise.resolve();
				};
				return capture();
			})
			.then(function () {
				starting = false;
				recording = true;
				if (button) {
					button.disabled = false;
					button.classList.add("recording");
					button.title = "Stop and transcribe";
				}
			})
			.catch(function (err) {
				starting = false;
				release();
				recording = false;
				idle(err && err.name === "NotAllowedError" ? "The microphone was refused" : "Dictation could not start");
			});
	}

	window.taskUI = window.taskUI || {};
	window.taskUI.voice = {
		draft: function (callback, target) {
			if (recording || starting) {
				stop();
				return;
			}
			start(callback, target);
		},
	};
})();

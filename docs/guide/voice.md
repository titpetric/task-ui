# Dictation

The microphone in a prompt box records a prompt and fills the box with its transcript. There is no orb window: the button is the whole interface.

## The composer microphone

Press the microphone to start a recording and press it again to stop and transcribe. The button turns red while the clip is captured. The words replace the prompt body, which stays editable before **Send**. The clip and the words it came out of are kept with the prompt under the thread, `threads/<threadID>/voice/<messageID>.wav` and `.txt`, and the message links the clip.

The browser sends the whole clip to `POST /api/voice/draft` once, as 16 kHz mono WAV, and gets back the words and the artifact path of the kept clip. A failure falls back to `POST /api/voice/transcribe`, which answers the words alone. Recording needs `note/edit` or `prompt/edit`, and keeping the clip needs `artifact/edit`; without it the words still fill the box and no clip is kept.

The **Dictations** rule on the [Data retention](settings.md#data-retention) page removes the clips, every version, 31 days on at the start.

## Speech to text

With the **Speech to text** integration set up, the instance transcribes: whisper.cpp reads the clip and answers the words. The integration names two paths, the `whisper-cli` binary and the ggml model, both built and downloaded by the `setup` job of the `stt` folder. `POST /api/voice/ready` reports whether the instance transcribes.

Two clips are read at once and a third is answered `429`, because each read is a whisper process holding up to 32 threads. The model has to run faster than the talking: a recording of a minute read back in two is a minute of waiting after the sentence ends. The `setup` job downloads `small.en`; time a clip of your own before trusting it.

Without a transcriber the microphone button does nothing useful: the words come back empty and the prompt stays as it was. A browser that transcribes on the device is not used.

## Speech out

A reply can be read out. The instance synthesiser is the `speak` job over piper in the `titpetric/stt` folder; it writes `<clip>.N.reply.wav` beside the clip, and the thread page plays it in an `<audio>` player. Without the job the thread still shows the reply and no audio is written.

## Removed

The orb window, its avatar, wake listening, voice chat with a person and the meeting rooms are archived under `task-ui-archive/orbs-stt-tts-voice-meetings`. Voice input is the composer microphone; a chat is read and written on the thread page, like any other thread.

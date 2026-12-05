import sys, time, torch, scipy.io.wavfile, numpy as np
from transformers import AutoProcessor, MusicgenForConditionalGeneration
outdir = sys.argv[1]
prompt = ("relaxed but positive electronic instrumental, soft steady drums with light hi-hats, "
          "warm synth pads, gentle melodic plucks, subtle groove, 108 bpm, modern tech "
          "background music, calm and confident, not aggressive, no vocals")
t0 = time.time()
proc = AutoProcessor.from_pretrained("facebook/musicgen-small")
model = MusicgenForConditionalGeneration.from_pretrained("facebook/musicgen-small")
inputs = proc(text=[prompt], padding=True, return_tensors="pt")
sr = model.config.audio_encoder.sampling_rate
for seed in (31, 47):
    torch.manual_seed(seed)
    audio = model.generate(**inputs, max_new_tokens=1450, do_sample=True, guidance_scale=3.0)
    data = audio[0, 0].cpu().numpy().astype(np.float32)
    out = f"{outdir}/mid_{seed}.wav"
    scipy.io.wavfile.write(out, rate=sr, data=data)
    print("done", out, round(len(data) / sr, 2), "s at", round(time.time() - t0), "s", flush=True)

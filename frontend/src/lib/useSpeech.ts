import { useEffect, useRef, useState } from "react";
import { AppService } from "../../bindings/github.com/ljwrer/my-booklex/internal/app";

export interface SpeechState {
  key: string;
  loading: boolean;
}

function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  if (typeof err === "string") return err;
  return "Something went wrong.";
}

// useSpeech plays synthesized speech through a single Audio element. `key`
// identifies which control started playback so the UI can show its state.
export function useSpeech() {
  const [speech, setSpeech] = useState<SpeechState | null>(null);
  const [audioError, setAudioError] = useState<string | null>(null);
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const speechRequestRef = useRef(0);
  const audioCacheRef = useRef<Map<string, string>>(new Map());

  const stopAudioPlayback = () => {
    speechRequestRef.current += 1;
    if (audioRef.current) {
      audioRef.current.pause();
      audioRef.current = null;
    }
  };

  const stopSpeech = () => {
    stopAudioPlayback();
    setSpeech(null);
  };

  useEffect(() => {
    return () => {
      speechRequestRef.current += 1;
      audioRef.current?.pause();
      audioRef.current = null;
    };
  }, []);

  const playSpeech = async (key: string, text: string) => {
    if (speech?.key === key) {
      stopSpeech();
      return;
    }
    stopSpeech();
    speechRequestRef.current += 1;
    const requestId = speechRequestRef.current;
    setAudioError(null);
    setSpeech({ key, loading: true });
    try {
      let audioSrc = audioCacheRef.current.get(text);
      if (!audioSrc) {
        const base64 = await AppService.SynthesizeSpeech(text);
        if (speechRequestRef.current !== requestId) return;
        if (!base64) throw new Error("Speech synthesis returned no audio.");
        audioSrc = `data:audio/wav;base64,${base64}`;
        audioCacheRef.current.set(text, audioSrc);
      }
      if (speechRequestRef.current !== requestId) return;

      const audio = new Audio(audioSrc);
      audioRef.current = audio;
      audio.onended = () => {
        if (audioRef.current === audio) {
          audioRef.current = null;
          setSpeech(null);
        }
      };
      audio.onerror = () => {
        if (audioRef.current === audio) {
          audioRef.current = null;
          setSpeech(null);
          setAudioError("Unable to play audio.");
        }
      };
      setSpeech({ key, loading: false });
      await audio.play();
    } catch (err) {
      if (speechRequestRef.current === requestId) {
        audioRef.current = null;
        setSpeech(null);
        setAudioError(errorMessage(err));
      }
    }
  };

  return { speech, audioError, setAudioError, playSpeech, stopSpeech };
}

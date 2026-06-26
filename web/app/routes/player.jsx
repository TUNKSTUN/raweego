import { useState, useEffect, useRef, useMemo } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { motion, AnimatePresence } from "framer-motion";
import {
  Play,
  Pause,
  SkipBack,
  SkipForward,
  ArrowLeft,
  Volume2,
  FileAudio,
  Loader,
  List,
  Settings,
} from "lucide-react";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { api } from "../services/api";
import ScatteredBlobs from "../components/ScatteredBlobs";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:3000";

const SentenceHighlighter = ({
  text,
  isActive,
  duration,
  currentTime,
  onSeek,
  onActiveSentenceChange,
}) => {
  const sentences = useMemo(() => {
    return text ? text.match(/[^.!?]+[.!?]*/g) || [text] : [];
  }, [text]);

  const { activeIndex, localProgress } = useMemo(() => {
    if (!isActive) return { activeIndex: -1, localProgress: 0 };
    if (!duration || duration <= 0) return { activeIndex: 0, localProgress: 0 };

    const totalChars = sentences.reduce((sum, s) => sum + s.length, 0);
    if (totalChars === 0) return { activeIndex: 0, localProgress: 0 };

    const progress = Math.min(1, Math.max(0, currentTime / duration));
    const targetChars = progress * totalChars;

    let accumulated = 0;
    for (let i = 0; i < sentences.length; i++) {
      const sentLen = sentences[i].length;
      if (targetChars <= accumulated + sentLen) {
        const localProg = (targetChars - accumulated) / sentLen;
        return {
          activeIndex: i,
          localProgress: Math.min(1, Math.max(0, localProg)),
        };
      }
      accumulated += sentLen;
    }
    return { activeIndex: sentences.length - 1, localProgress: 1 };
  }, [isActive, duration, currentTime, sentences]);

  useEffect(() => {
    if (isActive && onActiveSentenceChange) {
      onActiveSentenceChange(activeIndex);
    }
  }, [activeIndex, isActive]);

  const activeRef = useRef(null);

  useEffect(() => {
    if (activeRef.current && isActive) {
      activeRef.current.scrollIntoView({ behavior: "smooth", block: "center" });
    }
  }, [activeIndex, isActive]);

  const handleSentenceClick = (i) => {
    const totalChars = sentences.reduce((sum, s) => sum + s.length, 0);
    let charsBefore = 0;
    for (let j = 0; j < i; j++) {
      charsBefore += sentences[j].length;
    }
    const targetProgress = charsBefore / totalChars;
    const targetTime = targetProgress * duration;
    if (onSeek) onSeek(targetTime);
  };

  return (
    <>
      {sentences.map((sentence, i) => {
        const isCurrent = isActive && i === activeIndex;
        return (
          <span
            key={i}
            ref={isCurrent ? activeRef : null}
            onClick={(e) => {
              e.stopPropagation();
              handleSentenceClick(i);
            }}
            style={{
              marginRight: "0.25em",
              ...(isCurrent
                ? {
                    color: "var(--text-color)",
                    fontWeight: 600,
                    opacity: 1,
                    cursor: "pointer",
                    transition: "all 0.3s ease",
                    display: "inline",
                  }
                : {
                    color: "inherit",
                    opacity: isActive ? 0.5 : 0.3,
                    fontWeight: 400,
                    cursor: "pointer",
                    transition: "all 0.3s ease",
                  }),
            }}
          >
            {sentence}
          </span>
        );
      })}
    </>
  );
};

export default function Player() {
  const [searchParams] = useSearchParams();
  const docId = searchParams.get("doc_id");

  const [document, setDocument] = useState(null);
  const [manifest, setManifest] = useState(null);

  const [isProcessing, setIsProcessing] = useState(true);
  const [loadingStep, setLoadingStep] = useState("Initializing Engine...");

  const [activeChunkIndex, setActiveChunkIndex] = useState(0);
  const [isPlaying, setIsPlaying] = useState(false);
  const [playbackRate, setPlaybackRate] = useState(1);
  const [volume, setVolume] = useState(1);
  const [audioTime, setAudioTime] = useState(0);
  const [audioDuration, setAudioDuration] = useState(0);
  const [localSentenceIdx, setLocalSentenceIdx] = useState(0);
  const [showVolumeSlider, setShowVolumeSlider] = useState(false);

  const [providers, setProviders] = useState([]);
  const [voices, setVoices] = useState([]);
  const [selectedProvider, setSelectedProvider] = useState("pipertts");
  const [selectedVoice, setSelectedVoice] = useState("");
  const [fontSizeMultiplier, setFontSizeMultiplier] = useState(1);

  const audioRef = useRef(null);
  const hasTriggeredGenerationRef = useRef(false);

  useEffect(() => {
    api
      .getVoiceProviders()
      .then((res) =>
        setProviders(
          Array.isArray(res.data)
            ? res.data
            : res.data?.providers || res.providers || [],
        ),
      )
      .catch(console.error);
  }, []);

  useEffect(() => {
    if (selectedProvider) {
      api
        .getAvailableVoices(selectedProvider)
        .then((res) =>
          setVoices(
            Array.isArray(res.data)
              ? res.data
              : res.data?.voices || res.voices || [],
          ),
        )
        .catch(console.error);
    }
  }, [selectedProvider]);

  const handleVoiceChange = (voiceId) => {
    if (!docId) return;
    setSelectedVoice(voiceId);
    api
      .saveVoicePreference(docId, voiceId)
      .then(() => {
        audioRef.current?.pause();
        setIsPlaying(false);
        setManifest(null); // Force reload of audio
        setAudioTime(0);
        setIsProcessing(true); // Bring back loader
      })
      .catch(console.error);
  };

  const [elapsedSeconds, setElapsedSeconds] = useState(0);
  const isDemo = !docId;
  const [showPaywall, setShowPaywall] = useState(false);
  const [demoPlaysLeft, setDemoPlaysLeft] = useState(2);

  useEffect(() => {
    if (!isDemo) return;
    const today = new Date().toISOString().slice(0, 10);
    const key = `raweego_demo_plays_${today}`;
    try {
      const v = parseInt(localStorage.getItem(key) || "0", 10);
      setDemoPlaysLeft(Math.max(0, 2 - v));
    } catch (e) {
      setDemoPlaysLeft(2);
    }
  }, [isDemo]);

  const recordDemoPlay = () => {
    if (!isDemo) return;
    const today = new Date().toISOString().slice(0, 10);
    const key = `raweego_demo_plays_${today}`;
    try {
      const v = parseInt(localStorage.getItem(key) || "0", 10) || 0;
      const nv = v + 1;
      localStorage.setItem(key, String(nv));
      setDemoPlaysLeft(Math.max(0, 2 - nv));
    } catch (e) {
      // ignore
    }
  };

  // Fetch initial document info
  useEffect(() => {
    if (!docId) return;
    api
      .getDocument(docId)
      .then((res) => setDocument(res.data?.document || res.document))
      .catch(console.error);
  }, [docId]);

  // Manifest fetching & polling
  useEffect(() => {
    if (!docId) return;

    let pollInterval;

    const checkManifest = async () => {
      try {
        const res = await api.getAudioManifest(docId);
        const m = res.data || res;
        if (m) {
          if (!m.chunks || m.chunks.length === 0) {
            setLoadingStep("Extracting text and organizing chapters...");
            return;
          }

          // Start playing immediately if we have chunks, utilizing the streaming endpoint
          setManifest(m);
          setIsProcessing(false);

          const allReady = m.chunks.every((c) => c.status === "ready");
          if (allReady && pollInterval) clearInterval(pollInterval);
        }
      } catch (e) {
        // If manifest doesn't exist (404), trigger generation once
        if (
          (e.message.includes("404") ||
            e.message.toLowerCase().includes("not found")) &&
          !hasTriggeredGenerationRef.current
        ) {
          hasTriggeredGenerationRef.current = true;
          setLoadingStep("Triggering Narration Generation...");
          await api.generateAudio(docId, null).catch((err) => {
            console.error(err);
            if (pollInterval) clearInterval(pollInterval);
            setLoadingStep(
              "Failed to start narration. Please try re-uploading the document.",
            );
          });
        }
      }
    };

    checkManifest();
    pollInterval = setInterval(checkManifest, 3000);

    const timerInterval = setInterval(() => {
      setElapsedSeconds((prev) => prev + 1);
    }, 1000);

    return () => {
      clearInterval(pollInterval);
      clearInterval(timerInterval);
    };
  }, [docId]);

  // Audio Playback Control
  useEffect(() => {
    if (!audioRef.current) return;
    if (isPlaying) {
      audioRef.current
        .play()
        .catch((e) => console.error("Playback failed:", e));
    } else {
      audioRef.current.pause();
    }
  }, [isPlaying, activeChunkIndex]);

  useEffect(() => {
    if (audioRef.current) {
      audioRef.current.playbackRate = playbackRate;
      audioRef.current.volume = volume;
    }
  }, [playbackRate, volume, activeChunkIndex, isPlaying]);

  const handleSkipTime = (seconds) => {
    if (audioRef.current) {
      audioRef.current.currentTime += seconds;
      setAudioTime(audioRef.current.currentTime);
    }
  };

  const handleSeek = (time) => {
    if (audioRef.current) {
      audioRef.current.currentTime = time;
      setAudioTime(time);
      if (!isPlaying) setIsPlaying(true);
    }
  };

  // Global seek across entire document using scrubber percent
  const handleGlobalSeekPercent = (percent) => {
    if (!chunks || chunks.length === 0) return;
    // Build durations array (fallback to chunk.duration or 10s)
    const durations = chunks.map((c) => c.duration || 10);
    const total = durations.reduce((s, d) => s + d, 0) || 1;
    const target = percent * total;
    let acc = 0;
    let targetChunk = 0;
    for (let i = 0; i < durations.length; i++) {
      if (target <= acc + durations[i]) {
        targetChunk = i;
        break;
      }
      acc += durations[i];
    }
    const timeInChunk = Math.max(0, target - acc);
    setActiveChunkIndex(Math.min(targetChunk, chunks.length - 1));
    // After audio src updates, set time inside the chunk
    setTimeout(() => {
      if (audioRef.current) {
        try {
          audioRef.current.currentTime = timeInChunk;
          setAudioTime(timeInChunk);
          if (!isPlaying) setIsPlaying(true);
        } catch (e) {
          // ignore
        }
      }
    }, 120);
  };

  const handleAudioEnded = () => {
    const chunks = manifest?.chunks || [];
    if (activeChunkIndex < chunks.length - 1) {
      setActiveChunkIndex((prev) => prev + 1);
    } else {
      setIsPlaying(false);
    }
  };

  const chunks = manifest?.chunks || [];
  const currentChunk = chunks[activeChunkIndex] || {};
  // If cached audio URL exists, use it. Otherwise, hit the direct streaming endpoint.
  const currentAudioSrc = currentChunk.id
    ? currentChunk.audio_url
      ? currentChunk.audio_url.startsWith("http")
        ? currentChunk.audio_url
        : `${API_URL}${currentChunk.audio_url}`
      : `${API_URL}/api/v1/narrations/stream/${currentChunk.id}`
    : null;

  const { globalSentenceOffset, currentChunkSentenceCount } = useMemo(() => {
    let offset = 0;
    for (let i = 0; i < activeChunkIndex; i++) {
      const text = chunks[i]?.text || "";
      offset += (text.match(/[^.!?]+[.!?]*/g) || [text]).length;
    }
    const currentText = chunks[activeChunkIndex]?.text || "";
    const currentCount = (currentText.match(/[^.!?]+[.!?]*/g) || [currentText])
      .length;
    return {
      globalSentenceOffset: offset,
      currentChunkSentenceCount: currentCount,
    };
  }, [chunks, activeChunkIndex]);

  const totalSentences =
    document?.sentence_count || Math.max(1, chunks.length * 10);
  const globalProgressPercent = Math.min(
    100,
    Math.max(
      0,
      ((globalSentenceOffset +
        (audioDuration > 0
          ? (audioTime / audioDuration) * currentChunkSentenceCount
          : 0)) /
        totalSentences) *
        100,
    ),
  );

  return (
    <div className="player-container">
      <audio
        ref={audioRef}
        src={currentAudioSrc}
        onEnded={handleAudioEnded}
        onPause={() => setIsPlaying(false)}
        onPlay={() => setIsPlaying(true)}
        onLoadedMetadata={(e) => setAudioDuration(e.target.duration)}
        onTimeUpdate={(e) => setAudioTime(e.target.currentTime)}
      />

      {/* Hidden prefetch audio elements to build streaming cache and browser cache */}
      {chunks.slice(activeChunkIndex + 1, activeChunkIndex + 3).map((chunk) => {
        if (!chunk || !chunk.id) return null;
        const nextSrc =
          chunk.status === "ready" && chunk.audio_url
            ? chunk.audio_url.startsWith("http")
              ? chunk.audio_url
              : `${API_URL}${chunk.audio_url}`
            : `${API_URL}/api/v1/narrations/stream/${chunk.id}`;
        return (
          <audio
            key={`prefetch-${chunk.id}`}
            src={nextSrc}
            preload="auto"
            style={{ display: "none" }}
          />
        );
      })}

      <AnimatePresence mode="wait">
        {isProcessing ? (
          <motion.div
            key="loader"
            className="loader-screen"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0, scale: 0.95, filter: "blur(10px)" }}
            transition={{ duration: 0.8 }}
            style={{
              position: "relative",
              overflow: "hidden",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              minHeight: "100vh",
            }}
          >
            <div
              style={{
                position: "absolute",
                inset: 0,
                zIndex: 0,
                opacity: 0.5,
                pointerEvents: "none",
              }}
            >
              <ScatteredBlobs />
            </div>
            <div
              style={{
                zIndex: 1,
                position: "relative",
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                width: "100%",
                maxWidth: "800px",
                padding: "var(--space-lg)",
              }}
            >
              <motion.div
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: "var(--space-md)",
                  marginBottom: "var(--space-2xl)",
                }}
              >
                <div
                  style={{
                    padding: "var(--space-md)",
                    background: "rgba(255, 51, 102, 0.1)",
                    border: "1px solid var(--accent-color)",
                    borderRadius: "12px",
                  }}
                >
                  <FileAudio size={32} color="var(--accent-color)" />
                </div>
                <div>
                  <div
                    style={{
                      color: "var(--text-muted)",
                      fontSize: "0.8rem",
                      textTransform: "uppercase",
                      letterSpacing: "0.2em",
                      marginBottom: "4px",
                    }}
                  >
                    Processing Audio
                  </div>
                  <div style={{ fontSize: "1.5rem", fontWeight: 800 }}>
                    {document?.title || "Loading..."}
                  </div>
                </div>
              </motion.div>
              <div
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: "12px",
                  color: "var(--accent-color)",
                }}
              >
                <Loader className="spin" size={24} /> <span>{loadingStep}</span>
              </div>
            </div>
            <style>{`.spin { animation: spin 1s linear infinite; } @keyframes spin { 100% { transform: rotate(360deg); } }`}</style>
          </motion.div>
        ) : (
          <motion.div
            key="player"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ duration: 0.8 }}
            style={{
              width: "100%",
              height: "100%",
              display: "flex",
              flexDirection: "column",
            }}
          >
            <header className="player-header">
              <Link
                to="/dashboard"
                className="control-btn"
                style={{ gap: "var(--space-sm)" }}
              >
                <ArrowLeft size={24} />{" "}
                <span
                  style={{
                    fontWeight: 600,
                    textTransform: "uppercase",
                    letterSpacing: "0.05em",
                  }}
                >
                  Dashboard
                </span>
              </Link>
              <div style={{ textAlign: "center" }}>
                <h2 style={{ fontSize: "1rem", fontWeight: 800 }}>
                  {document?.title || "Document"}
                </h2>
                <span
                  style={{ fontSize: "0.8rem", color: "var(--text-muted)" }}
                >
                  {document?.total_pages
                    ? `${document.total_pages} Pages • `
                    : ""}
                  {document?.sentence_count || chunks.length} Sentences
                </span>
              </div>

              <Sheet>
                <SheetTrigger asChild>
                  <button
                    className="control-btn"
                    style={{ gap: "var(--space-sm)" }}
                  >
                    <List size={24} />{" "}
                    <span
                      style={{
                        fontWeight: 600,
                        textTransform: "uppercase",
                        letterSpacing: "0.05em",
                      }}
                    >
                      Where are we?
                    </span>
                  </button>
                </SheetTrigger>
                <SheetContent
                  className="overflow-y-auto"
                  style={{
                    background: "var(--bg-color)",
                    border: "1px solid var(--border-color)",
                    color: "var(--text-color)",
                    margin: "16px",
                    padding: "32px",
                    height: "calc(100vh - 32px)",
                    borderRadius: "24px",
                  }}
                >
                  <SheetHeader>
                    <SheetTitle style={{ color: "var(--text-color)" }}>
                      Table of Contents
                    </SheetTitle>
                    <SheetDescription style={{ color: "var(--text-muted)" }}>
                      Navigate through the document's chapters.
                    </SheetDescription>
                  </SheetHeader>
                  <div
                    style={{
                      marginTop: "var(--space-xl)",
                      display: "flex",
                      flexDirection: "column",
                      gap: "var(--space-md)",
                    }}
                  >
                    {document?.toc &&
                      (() => {
                        try {
                          const tocList =
                            typeof document.toc === "string"
                              ? JSON.parse(document.toc)
                              : document.toc;
                          if (!tocList || tocList.length === 0)
                            return (
                              <div style={{ color: "var(--text-muted)" }}>
                                No TOC found.
                              </div>
                            );
                          return tocList.map((chapter, i) => {
                            // Map TOC index to chunk index proportionally when counts differ
                            const mappedChunkIndex = Math.min(
                              chunks.length - 1,
                              Math.floor((i / Math.max(1, tocList.length)) * chunks.length),
                            );
                            // Map active chunk back to toc index to highlight
                            const activeTocIndex = Math.floor(
                              (activeChunkIndex / Math.max(1, chunks.length)) * tocList.length,
                            );
                            const isActiveToc = i === activeTocIndex;
                            return (
                              <div
                                key={i}
                                style={{
                                  padding: "var(--space-md)",
                                  borderRadius: "8px",
                                  background: isActiveToc
                                    ? "rgba(255, 51, 102, 0.1)"
                                    : "transparent",
                                  border: isActiveToc
                                    ? "1px solid var(--accent-color)"
                                    : "1px solid var(--border-color)",
                                  cursor: "pointer",
                                }}
                                onClick={() => setActiveChunkIndex(mappedChunkIndex)}
                              >
                                <div
                                  style={{
                                    fontWeight: 600,
                                    color: isActiveToc
                                      ? "var(--accent-color)"
                                      : "var(--text-color)",
                                  }}
                                >
                                  {chapter.title}
                                </div>
                              </div>
                            );
                          });
                        } catch (e) {
                          return null;
                        }
                      })()}
                    {!document?.toc && (
                      <div
                        style={{
                          color: "var(--text-muted)",
                          textAlign: "center",
                          marginTop: "var(--space-lg)",
                        }}
                      >
                        No Table of Contents extracted.
                      </div>
                    )}
                  </div>
                </SheetContent>
              </Sheet>
            </header>

            <main className="teleprompter-area">
              <div
                className="teleprompter-text"
                style={{
                  paddingTop: "30vh",
                  paddingBottom: "50vh",
                  "--font-scale": fontSizeMultiplier,
                }}
              >
                {chunks.map((chunk, idx) => (
                  <motion.p
                    key={idx}
                    className={
                      idx === activeChunkIndex ? "teleprompter-active" : ""
                    }
                    animate={{
                      opacity: idx === activeChunkIndex ? 1 : 0.3,
                      scale: idx === activeChunkIndex ? 1.02 : 1,
                      x: idx === activeChunkIndex ? 10 : 0,
                    }}
                    onClick={() => {
                      setActiveChunkIndex(idx);
                      setIsPlaying(true);
                    }}
                    style={{
                      cursor: "pointer",
                      marginBottom: "var(--space-lg)",
                      lineHeight: "1.6",
                    }}
                  >
                    <SentenceHighlighter
                      text={chunk.text}
                      isActive={idx === activeChunkIndex}
                      duration={
                        idx === activeChunkIndex
                          ? audioDuration
                          : chunk.duration || 10
                      }
                      currentTime={idx === activeChunkIndex ? audioTime : 0}
                      onSeek={handleSeek}
                      onActiveSentenceChange={(i) => {
                        if (idx === activeChunkIndex) setLocalSentenceIdx(i);
                      }}
                    />
                  </motion.p>
                ))}
              </div>
            </main>

            <footer className="player-footer">
              <div className="scrubber-container">
                <span>{localSentenceIdx + 1}</span>
                <div
                  className="scrubber"
                  onClick={(e) => {
                    const rect = e.currentTarget.getBoundingClientRect();
                    const x = e.clientX - rect.left;
                    const pct = Math.min(1, Math.max(0, x / rect.width));
                    handleGlobalSeekPercent(pct);
                  }}
                >
                  <div
                    className="scrubber-progress"
                    style={{ width: `${globalProgressPercent}%` }}
                  />
                  <div
                    className="scrubber-handle"
                    style={{ left: `${globalProgressPercent}%` }}
                  />
                </div>
                <span>{document?.sentence_count || "-"}</span>
              </div>

              <div className="audio-controls">
                <div
                  style={{
                    position: "relative",
                    display: "flex",
                    alignItems: "center",
                  }}
                  onMouseEnter={() => setShowVolumeSlider(true)}
                  onMouseLeave={() => setShowVolumeSlider(false)}
                >
                  <button className="control-btn">
                    <Volume2 size={24} />
                  </button>
                  <AnimatePresence>
                    {showVolumeSlider && (
                      <motion.div
                        initial={{ opacity: 0, y: 10, scale: 0.9 }}
                        animate={{ opacity: 1, y: 0, scale: 1 }}
                        exit={{ opacity: 0, y: 10, scale: 0.9 }}
                        transition={{ duration: 0.2 }}
                        style={{
                          position: "absolute",
                          bottom: "100%",
                          left: "50%",
                          transform: "translateX(-50%)",
                          background: "var(--card-bg)",
                          padding: "var(--space-md) var(--space-sm)",
                          borderRadius: "12px",
                          border: "1px solid var(--border-color)",
                          display: "flex",
                          flexDirection: "column",
                          alignItems: "center",
                          marginBottom: "var(--space-sm)",
                          zIndex: 50,
                        }}
                      >
                        <input
                          type="range"
                          min="0"
                          max="1"
                          step="0.05"
                          value={volume}
                          onChange={(e) =>
                            setVolume(parseFloat(e.target.value))
                          }
                          style={{
                            writingMode: "bt-lr",
                            WebkitAppearance: "slider-vertical",
                            width: "8px",
                            height: "100px",
                            accentColor: "var(--accent-color)",
                          }}
                        />
                      </motion.div>
                    )}
                  </AnimatePresence>
                </div>

                <div
                  style={{
                    display: "flex",
                    gap: "var(--space-md)",
                    alignItems: "center",
                  }}
                >
                  <button
                    className="control-btn"
                    onClick={() => handleSkipTime(-15)}
                  >
                    <SkipBack size={28} />
                  </button>
                  <button
                    className="play-btn"
                    onClick={() => {
                      if (isDemo && demoPlaysLeft <= 0 && !isPlaying) {
                        setShowPaywall(true);
                        return;
                      }
                      // Toggle play. If starting play in demo, record it.
                      const starting = !isPlaying;
                      setIsPlaying(!isPlaying);
                      if (isDemo && starting) recordDemoPlay();
                    }}
                  >
                    {isPlaying ? (
                      <Pause size={28} />
                    ) : (
                      <Play size={28} style={{ marginLeft: "4px" }} />
                    )}
                  </button>
                  <button
                    className="control-btn"
                    onClick={() => handleSkipTime(15)}
                  >
                    <SkipForward size={28} />
                  </button>
                </div>

                <Sheet>
                  <SheetTrigger asChild>
                    <button className="control-btn">
                      <Settings size={24} />
                    </button>
                  </SheetTrigger>
                  <SheetContent
                    side="bottom"
                    style={{
                      background: "var(--card-bg)",
                      border: "1px solid var(--border-color)",
                      color: "var(--text-color)",
                      borderRadius: "24px",
                      margin: "0 auto 24px auto",
                      padding: "32px",
                      width: "calc(100% - 32px)",
                      maxWidth: "800px",
                      maxHeight: "80vh",
                      overflowY: "auto",
                    }}
                  >
                    <SheetHeader>
                      <SheetTitle style={{ color: "var(--text-color)" }}>
                        Audio Controls
                      </SheetTitle>
                      <SheetDescription style={{ color: "var(--text-muted)" }}>
                        Adjust your listening experience
                      </SheetDescription>
                    </SheetHeader>
                    <div
                      style={{
                        marginTop: "var(--space-xl)",
                        display: "flex",
                        flexDirection: "column",
                        gap: "var(--space-xl)",
                      }}
                    >
                      {/* Playback Speed */}
                      <div>
                        <div
                          style={{
                            fontSize: "0.8rem",
                            textTransform: "uppercase",
                            letterSpacing: "0.1em",
                            fontWeight: 600,
                            color: "var(--text-muted)",
                            marginBottom: "var(--space-md)",
                          }}
                        >
                          Playback Speed
                        </div>
                        <div
                          style={{
                            display: "flex",
                            gap: "var(--space-sm)",
                            flexWrap: "wrap",
                          }}
                        >
                          {[0.75, 1.0, 1.25, 1.5, 2.0].map((speed) => (
                            <button
                              key={speed}
                              onClick={() => setPlaybackRate(speed)}
                              style={{
                                background:
                                  playbackRate === speed
                                    ? "var(--accent-color)"
                                    : "transparent",
                                border: `1px solid ${playbackRate === speed ? "var(--accent-color)" : "var(--border-color)"}`,
                                color:
                                  playbackRate === speed
                                    ? "white"
                                    : "var(--text-color)",
                                padding: "var(--space-sm) var(--space-md)",
                                borderRadius: "100px",
                                fontWeight: 600,
                                transition: "all 0.2s",
                              }}
                            >
                              {speed}x
                            </button>
                          ))}
                        </div>
                      </div>

                      {/* Font Size */}
                      <div>
                        <div
                          style={{
                            fontSize: "0.8rem",
                            textTransform: "uppercase",
                            letterSpacing: "0.1em",
                            fontWeight: 600,
                            color: "var(--text-muted)",
                            marginBottom: "var(--space-md)",
                          }}
                        >
                          Font Size
                        </div>
                        <div
                          style={{
                            display: "flex",
                            gap: "var(--space-sm)",
                            flexWrap: "wrap",
                          }}
                        >
                          {[
                            { label: "A-", value: 0.8 },
                            { label: "A", value: 1.0 },
                            { label: "A+", value: 1.25 },
                            { label: "A++", value: 1.5 },
                          ].map((opt) => (
                            <button
                              key={opt.value}
                              onClick={() => setFontSizeMultiplier(opt.value)}
                              style={{
                                background:
                                  fontSizeMultiplier === opt.value
                                    ? "var(--accent-color)"
                                    : "transparent",
                                border: `1px solid ${fontSizeMultiplier === opt.value ? "var(--accent-color)" : "var(--border-color)"}`,
                                color:
                                  fontSizeMultiplier === opt.value
                                    ? "white"
                                    : "var(--text-color)",
                                padding: "var(--space-sm) var(--space-md)",
                                borderRadius: "100px",
                                fontWeight: 600,
                                transition: "all 0.2s",
                              }}
                            >
                              {opt.label}
                            </button>
                          ))}
                        </div>
                      </div>

                      {/* Volume Slider */}
                      <div>
                        <div
                          style={{
                            fontSize: "0.8rem",
                            textTransform: "uppercase",
                            letterSpacing: "0.1em",
                            fontWeight: 600,
                            color: "var(--text-muted)",
                            marginBottom: "var(--space-md)",
                          }}
                        >
                          Volume
                        </div>
                        <input
                          type="range"
                          min="0"
                          max="1"
                          step="0.05"
                          value={volume}
                          onChange={(e) =>
                            setVolume(parseFloat(e.target.value))
                          }
                          style={{
                            width: "100%",
                            accentColor: "var(--accent-color)",
                            height: "4px",
                            background: "var(--border-color)",
                            borderRadius: "4px",
                            appearance: "none",
                            outline: "none",
                          }}
                        />
                      </div>

                      {/* Voice Selection */}
                      <div>
                        <div
                          style={{
                            fontSize: "0.8rem",
                            textTransform: "uppercase",
                            letterSpacing: "0.1em",
                            fontWeight: 600,
                            color: "var(--text-muted)",
                            marginBottom: "var(--space-md)",
                          }}
                        >
                          Narrator Voice
                        </div>
                        <div style={{ position: "relative" }}>
                          <select
                            value={selectedVoice}
                            onChange={(e) => handleVoiceChange(e.target.value)}
                            style={{
                              width: "100%",
                              background: "var(--bg-color)",
                              border: "1px solid var(--border-color)",
                              color: "var(--text-color)",
                              padding: "var(--space-md)",
                              borderRadius: "12px",
                              fontSize: "1rem",
                              fontWeight: 600,
                              appearance: "none",
                              cursor: "pointer",
                              outline: "none",
                            }}
                          >
                            <option value="" disabled>
                              Select a voice
                            </option>
                            {voices.map((v) => (
                              <option key={v.id} value={v.id}>
                                {v.name || v.display_name}
                              </option>
                            ))}
                          </select>
                          <div
                            style={{
                              position: "absolute",
                              right: "16px",
                              top: "50%",
                              transform: "translateY(-50%)",
                              pointerEvents: "none",
                              color: "var(--text-muted)",
                              fontSize: "0.8rem",
                            }}
                          >
                            ▼
                          </div>
                        </div>
                        {voices.length === 0 && (
                          <div
                            style={{
                              color: "var(--text-muted)",
                              fontSize: "0.9rem",
                              marginTop: "var(--space-xs)",
                            }}
                          >
                            Loading voices...
                          </div>
                        )}
                      </div>
                    </div>
                  </SheetContent>
                </Sheet>
              </div>
            </footer>
          </motion.div>
        )}
      </AnimatePresence>
      {/* Paywall modal for demo limit reached */}
      {showPaywall && (
        <div
          style={{
            position: "fixed",
            inset: 0,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            background: "rgba(0,0,0,0.6)",
            zIndex: 9999,
          }}
          onClick={() => setShowPaywall(false)}
        >
          <div
            role="dialog"
            aria-modal="true"
            onClick={(e) => e.stopPropagation()}
            style={{
              width: "min(720px, 92%)",
              background: "var(--bg-color)",
              border: "1px solid var(--border-color)",
              padding: "var(--space-2xl)",
              borderRadius: "12px",
              color: "var(--text-color)",
            }}
          >
            <h3 style={{ marginBottom: "var(--space-md)", fontWeight: 800 }}>
              Demo limit reached
            </h3>
            <p style={{ color: "var(--text-muted)", marginBottom: "var(--space-lg)" }}>
              Demo playback is limited to 2 sessions per day. Upgrade to a paid
              plan to remove limits and access full previews.
            </p>
            <div style={{ display: "flex", gap: "var(--space-md)" }}>
              <Link to="/pricing" className="btn btn-accent" onClick={() => setShowPaywall(false)}>
                View Pricing
              </Link>
              <button className="btn" onClick={() => setShowPaywall(false)}>
                Close
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}


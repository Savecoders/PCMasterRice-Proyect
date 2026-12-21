export function BrandPrismMark({ className = "size-8" }: { className?: string }) {
  return (
    <svg viewBox="0 0 64 58" fill="none" aria-hidden="true" className={className}>
      {/* Architectural PcMasterPiece faceted P-monolith */}
      <path d="M12 54V8L26 4V54H12Z" fill="#141415" />
      <path d="M26 4L54 20L46 34L26 22V4Z" fill="#2d2d31" />
      <path d="M54 20L38 40L26 33L40 24L54 20Z" fill="#1b1b1e" />
      {/* Machined chassis accent facet */}
      <path d="M32 39L46 54H34L26 44L32 39Z" fill="#c83e0b" />
    </svg>
  );
}

export function BrandMonolith({ className = "w-56 h-auto" }: { className?: string }) {
  return (
    <svg viewBox="0 0 260 236" fill="none" aria-hidden="true" className={className}>
      <defs>
        <linearGradient
          id="pcm-monolith-spine"
          x1="48"
          y1="16"
          x2="112"
          y2="220"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0%" stopColor="#3e3e43" />
          <stop offset="100%" stopColor="#19191c" />
        </linearGradient>
        <linearGradient
          id="pcm-monolith-wing"
          x1="106"
          y1="16"
          x2="222"
          y2="144"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0%" stopColor="#525258" />
          <stop offset="60%" stopColor="#303035" />
          <stop offset="100%" stopColor="#1e1e22" />
        </linearGradient>
        <linearGradient
          id="pcm-monolith-under"
          x1="106"
          y1="112"
          x2="214"
          y2="168"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0%" stopColor="#26262a" />
          <stop offset="100%" stopColor="#141417" />
        </linearGradient>
        <linearGradient
          id="pcm-monolith-core"
          x1="112"
          y1="154"
          x2="188"
          y2="220"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0%" stopColor="#7c4a36" />
          <stop offset="100%" stopColor="#2a1f1b" />
        </linearGradient>
      </defs>
      {/* Vertical machined P-pillar */}
      <path d="M50 220V32L106 16V220H50Z" fill="url(#pcm-monolith-spine)" />
      {/* Chamfered upper bevel wing */}
      <path d="M106 16L220 82L186 140L106 92V16Z" fill="url(#pcm-monolith-wing)" />
      {/* Specular ridge seam */}
      <path d="M106 16L118 23V99L106 92V16Z" fill="#6b6b73" fillOpacity="0.4" />
      {/* Lower return facet forming the P counter */}
      <path d="M220 82L154 164L106 136L164 102L220 82Z" fill="url(#pcm-monolith-under)" />
      {/* Precision anodized copper-graphite kick facet */}
      <path d="M132 158L192 220H142L106 178L132 158Z" fill="url(#pcm-monolith-core)" />
    </svg>
  );
}

export function BrandLockup({ className = "" }: { className?: string }) {
  return (
    <span className={`inline-flex flex-col items-start gap-1 ${className}`}>
      <BrandPrismMark className="h-8 w-8" />
      <span className="text-sm font-semibold tracking-[-0.03em] text-foreground">
        PcMasterPiece
      </span>
    </span>
  );
}

export function GoogleIcon({ className = "size-5" }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className={className}>
      <path
        fill="#EA4335"
        d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53Z"
      />
      <path
        fill="#4285F4"
        d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1Z"
      />
      <path
        fill="#FBBC05"
        d="M5.84 14.09a7.12 7.12 0 0 1 0-4.18V7.07H2.18a11 11 0 0 0 0 9.86l3.66-2.84Z"
      />
      <path
        fill="#34A853"
        d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23Z"
      />
    </svg>
  );
}

export function LinkedInIcon({ className = "size-5" }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className={className}>
      <path
        fill="#0A66C2"
        d="M20.45 20.45h-3.56v-5.57c0-1.33-.02-3.04-1.85-3.04-1.85 0-2.14 1.45-2.14 2.94v5.67H9.35V9h3.41v1.56h.05c.48-.9 1.64-1.85 3.37-1.85 3.6 0 4.27 2.37 4.27 5.46v6.28ZM5.34 7.43a2.06 2.06 0 1 1 0-4.12 2.06 2.06 0 0 1 0 4.12ZM7.12 20.45H3.56V9h3.56v11.45ZM22.22 0H1.77C.79 0 0 .77 0 1.73v20.54C0 23.23.79 24 1.77 24h20.45c.98 0 1.78-.77 1.78-1.73V1.73C24 .77 23.2 0 22.22 0Z"
      />
    </svg>
  );
}

export function FacebookIcon({ className = "size-5" }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className={className}>
      <circle cx="12" cy="12" r="11" fill="#1877F2" />
      <path
        fill="#FFFFFF"
        d="M15.12 15.32 15.6 12h-3.12V9.85c0-.91.45-1.8 1.88-1.8h1.45V5.22s-1.32-.22-2.58-.22c-2.63 0-4.35 1.59-4.35 4.48V12H6v3.32h2.88v7.63a11.1 11.1 0 0 0 3.6 0v-7.63h2.64Z"
      />
    </svg>
  );
}

export function MailIcon({ className = "size-[18px]" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.75"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="m3 7 9 6 9-6" />
    </svg>
  );
}

export function LockIcon({ className = "size-[18px]" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.75"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <rect x="5" y="11" width="14" height="10" rx="2" />
      <path d="M8 11V7a4 4 0 0 1 8 0v4" />
    </svg>
  );
}

export function UserFieldIcon({ className = "size-[18px]" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.75"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <circle cx="12" cy="8" r="4" />
      <path d="M5 20a7 7 0 0 1 14 0" />
    </svg>
  );
}

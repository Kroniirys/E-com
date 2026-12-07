import { useId } from 'react'
export default function RoomIllustration() {
  const id = useId()
  return (
    <svg viewBox="0 0 520 400" fill="none" aria-hidden="true" className="room-illustration">
      <defs>
        <linearGradient
          id={`${id}-wall`}
          x1="40"
          y1="30"
          x2="450"
          y2="370"
          gradientUnits="userSpaceOnUse"
        >
          <stop stopColor="#f8f3e6" />
          <stop offset="1" stopColor="#f2d997" />
        </linearGradient>
        <linearGradient
          id={`${id}-chair`}
          x1="210"
          y1="180"
          x2="350"
          y2="320"
          gradientUnits="userSpaceOnUse"
        >
          <stop stopColor="#bd8f3c" />
          <stop offset="1" stopColor="#80602e" />
        </linearGradient>
      </defs>
      <rect x="20" y="15" width="480" height="370" rx="120" fill={`url(#${id}-wall)`} />
      <path
        d="M87 254V118a75 75 0 0 1 150 0v136H87Z"
        fill="#fdfbf4"
        stroke="#dac28a"
        strokeWidth="5"
      />
      <path d="M162 45v208M88 147h149" stroke="#dac28a" strokeWidth="4" />
      <circle cx="203" cy="99" r="23" fill="#e6cd8d" opacity=".7" />
      <path d="m89 254 148-74v74H89Z" fill="#f4e0af" />
      <ellipse cx="288" cy="340" rx="172" ry="24" fill="#acb59c" opacity=".2" />
      <path
        d="m239 285-12 57m105-57 12 57"
        stroke="#675747"
        strokeWidth="9"
        strokeLinecap="round"
      />
      <rect x="218" y="161" width="135" height="131" rx="51" fill={`url(#${id}-chair)`} />
      <rect x="207" y="257" width="162" height="53" rx="22" fill="#9d7334" />
      <rect x="200" y="217" width="27" height="77" rx="13" fill="#c29a54" />
      <rect x="344" y="217" width="27" height="77" rx="13" fill="#c29a54" />
      <path d="m256 212 28-12 26 52-34 15-20-55Z" fill="#dfd5b9" />
      <path d="M135 267v66m-31 0h63" stroke="#a68b6c" strokeWidth="7" strokeLinecap="round" />
      <ellipse cx="135" cy="264" rx="48" ry="12" fill="#bda381" />
      <path d="M406 319V166" stroke="#706b56" strokeWidth="4" />
      <path d="m370 167 22-54h29l22 54h-73Z" fill="#d3ae70" />
      <ellipse cx="406" cy="167" rx="36" ry="7" fill="#ba945c" />
      <ellipse cx="406" cy="327" rx="25" ry="6" fill="#706b56" />
      <path d="m108 242 4-28h23l5 28h-32Z" fill="#bd8065" />
      <path
        d="M125 215v-54m0 32c-20-2-27-18-23-29 18 0 26 13 23 29Zm0-15c17 0 28-11 26-27-18-1-29 11-26 27Z"
        fill="#6c8562"
      />
      <path d="m100 93 7 7m-7 0 7-7m330 162 9 9m-9 0 9-9" stroke="#c3b888" strokeWidth="2" />
    </svg>
  )
}

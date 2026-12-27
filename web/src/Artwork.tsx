// Isometric container, with the mascot and glow between its back and front faces.
export function Artwork() {
  return (
    <svg
      className="art"
      viewBox="0 0 560 490"
      role="img"
      aria-label="A mint green ghost floating out of a Docker shipping container"
    >
      <defs>
        <linearGradient id="body" x1=".1" y1=".2" x2=".85" y2=".85">
          <stop stopColor="#bbffe9" />
          <stop offset=".52" stopColor="#65efbc" />
          <stop offset="1" stopColor="#2bd99c" />
        </linearGradient>
        <linearGradient id="panel" x2=".4" y2="1">
          <stop stopColor="#3b4646" />
          <stop offset="1" stopColor="#20292b" />
        </linearGradient>
        <linearGradient id="well" x2="0" y2="1">
          <stop stopColor="#16483f" />
          <stop offset=".65" stopColor="#30e3aa" />
          <stop offset="1" stopColor="#d3fff0" />
        </linearGradient>
        <radialGradient id="aura">
          <stop stopColor="#6df9c4" stopOpacity=".56" />
          <stop offset="1" stopColor="#84fcd4" stopOpacity="0" />
        </radialGradient>
        <pattern id="grid" width="90" height="44" patternUnits="userSpaceOnUse">
          <path
            d="M0 0 90 44M0 44 90 0"
            stroke="#8db3a8"
            strokeOpacity=".38"
            strokeWidth=".85"
          />
        </pattern>
        <radialGradient id="fade">
          <stop offset=".45" stopColor="white" />
          <stop offset="1" />
        </radialGradient>
        <mask id="ground">
          <ellipse cx="285" cy="322" rx="300" ry="160" fill="url(#fade)" />
        </mask>
        <path
          id="star"
          d="M0-15Q1-2 12 0Q1 2 0 15Q-1 2-12 0Q-1-2 0-15Z"
          stroke="#15221e"
          strokeWidth="2"
          strokeLinejoin="round"
        />
        <g id="cube" stroke="#1e3830" strokeWidth="1.9" strokeLinejoin="round">
          <path d="M0-20 21-10 21 13 0 24-21 13-21-10Z" fill="#9af5d3" />
          <path d="M0 0 21-10V13L0 24Z" fill="#46cc9b" />
          <path d="M-21-10 0-20 21-10 0 0Z" fill="#d5ffef" />
          <path d="m-10-15 21 10v8" fill="none" />
        </g>
        <g id="bar" stroke="#101717" strokeWidth="2">
          <rect width="12" height="103" rx="2.7" fill="#182223" />
          <path d="M3 98V4h6" stroke="#505c5c" fill="none" strokeWidth="1.6" />
        </g>
      </defs>
      <path fill="url(#grid)" mask="url(#ground)" d="M0 140h560v350H0z" />
      <ellipse cx="291" cy="219" rx="254" ry="220" fill="url(#aura)" />
      <path
        d="M45 306 117 271M428 336 535 285M384 376 472 417M93 123 93 202 153 232M479 148V223L421 252"
        stroke="#718d85"
        strokeDasharray="5 6"
        fill="none"
        strokeWidth="1.6"
      />
      <g fill="#141f1c">
        <circle cx="45" cy="306" r="3" />
        <circle cx="535" cy="285" r="3" />
        <circle cx="472" cy="417" r="3" />
      </g>
      <use href="#cube" x="93" y="112" />
      <use href="#cube" transform="translate(479 137) scale(.82)" />
      <use href="#star" x="147" y="171" fill="#fff" />
      <use href="#star" x="409" y="80" fill="#54eab0" />
      <use
        href="#star"
        transform="translate(392 118) scale(.48)"
        fill="#172822"
      />
      <use
        href="#star"
        transform="translate(157 74) scale(.52)"
        fill="#172822"
      />
      <use
        href="#star"
        transform="translate(497 322) scale(.75)"
        fill="#8af3c5"
      />
      <use
        href="#star"
        transform="translate(75 264) scale(.62)"
        fill="#5cdbac"
      />
      <path d="M84 329 242 255 467 358 321 439Z" fill="#24483e" opacity=".12" />
      <path
        d="M110 322 246 256 459 355 322 426Z"
        fill="#152925"
        opacity=".23"
      />
      <g stroke="#111b1b" strokeWidth="3.5" strokeLinejoin="round">
        <path d="M109 204 241 142 457 232 323 301Z" fill="#506060" />
        <path d="M125 204 241 151 442 233 323 292Z" fill="url(#well)" />
        <path d="M241 151v60" strokeWidth="2" opacity=".5" />
      </g>
      <g
        stroke="#101c1a"
        strokeWidth="3.8"
        strokeLinejoin="round"
        strokeLinecap="round"
      >
        <path
          d="M180 207C208 180 176 121 216 81C254 42 326 44 356 101C374 135 360 171 383 200Q395 219 373 231Q362 236 345 223L338 219Q322 264 289 238L277 228Q250 261 222 226L217 220Q193 236 179 225Q171 218 180 207Z"
          fill="url(#body)"
        />
        <path
          d="M212 133Q217 74 275 71"
          stroke="white"
          strokeWidth="7"
          opacity=".82"
          fill="none"
        />
        <path d="M211 147v4" stroke="white" strokeWidth="6" opacity=".8" />
        <path
          d="M353 147Q350 194 370 213M203 211Q220 199 231 214M305 229Q319 234 327 212"
          fill="none"
          stroke="#23c58f"
          strokeWidth="6"
          opacity=".7"
        />
        <g fill="#142321" stroke="none">
          <ellipse cx="238" cy="146" rx="9" ry="15" />
          <ellipse cx="306" cy="149" rx="9" ry="15" />
          <circle cx="236" cy="141" r="2.5" fill="#fff" />
          <circle cx="304" cy="144" r="2.5" fill="#fff" />
        </g>
        <path d="M261 157Q270 171 281 158" fill="none" strokeWidth="5" />
        <g fill="#f7ac98" stroke="none">
          <ellipse cx="222" cy="167" rx="10" ry="5" />
          <ellipse cx="322" cy="170" rx="10" ry="5" />
        </g>
      </g>
      <g stroke="#14201e" strokeLinecap="round" strokeWidth="3">
        <path d="m186 108-14-9m19-7-8-14m196 73 15-6m-13 18 11 2" />
      </g>
      <g
        transform="matrix(1 .444 0 1 109 204)"
        stroke="#101717"
        strokeLinejoin="round"
      >
        <rect width="214" height="121" fill="url(#panel)" strokeWidth="3.5" />
        {Array.from({ length: 10 }, (_, i) => (
          <use key={i} href="#bar" x={11 + i * 20} y="9" />
        ))}
        <path d="M1 8H214M1 113H214" strokeWidth="2" />
        <path d="M2 3H212M2 116H212" stroke="#71807e" strokeWidth="2" />
        <g
          transform="translate(68 30)"
          fill="#f4fffb"
          stroke="#182222"
          strokeLinejoin="round"
          strokeWidth="1.5"
        >
          {[0, 1, 2, 3, 4, 5, 6, 7, 8].map((i) => (
            <rect
              key={i}
              width="10"
              height="9"
              x={9 + (i < 5 ? i : i < 8 ? i - 4 : 3) * 10}
              y={i < 5 ? 23 : i < 8 ? 14 : 5}
            />
          ))}
          <path d="M1 33H57Q65 33 66 29Q61 21 67 14Q74 18 75 25Q82 23 88 27Q85 35 74 35Q67 59 36 59Q6 59 1 33Z" />
        </g>
        {[5, 208].map((x) => (
          <g key={x}>
            <circle cx={x} cy="4" r="2" />
            <circle cx={x} cy="117" r="2" />
          </g>
        ))}
      </g>
      <g
        transform="matrix(1 -.5 0 1 323 299)"
        stroke="#0f1718"
        strokeLinejoin="round"
      >
        <rect width="134" height="121" fill="#1d2627" strokeWidth="3.5" />
        {[7, 69].map((x) => (
          <g key={x} transform={`translate(${x} 9)`}>
            <rect width="58" height="103" fill="#283335" strokeWidth="2" />
            {[6, 31, 56, 81].map((y) => (
              <rect
                key={y}
                x="5"
                y={y}
                width="48"
                height="16"
                rx="2"
                fill="#1b2425"
                strokeWidth="1.5"
              />
            ))}
            {[13, 42].map((k) => (
              <g key={k}>
                <rect
                  x={k}
                  y="-3"
                  width="5"
                  height="109"
                  fill="#76827f"
                  strokeWidth="1.7"
                />
                {[11, 72].map((y) => (
                  <rect
                    key={y}
                    x={k - 2}
                    y={y}
                    width="9"
                    height="6"
                    fill="#94a09c"
                    strokeWidth="1.5"
                  />
                ))}
              </g>
            ))}
          </g>
        ))}
        <path d="M2 4H132M2 116H132" stroke="#536260" strokeWidth="2.4" />
        <rect x="80" y="47" width="25" height="10" rx="1" fill="#84efc4" />
        <path d="M83 50h18m-18 3h11" strokeWidth="1.5" />
      </g>
    </svg>
  );
}

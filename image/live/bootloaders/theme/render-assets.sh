#!/bin/sh
# Erzeugt die PNG-Bilder des GRUB-Themes (Farben aus frontend/src/style.css, dunkles Design).
# Aufruf auf dem Entwicklungsrechner: image/live/bootloaders/theme/render-assets.sh
# Voraussetzung: rsvg-convert (brew install librsvg). Die PNGs sind eingecheckt, der ISO-Build braucht das nicht.
set -eu
cd "$(dirname "$0")"

svg() { # svg <ausgabe.png> <breite> <höhe>   (SVG-Quelltext auf stdin)
	rsvg-convert -w "$2" -h "$3" -o "$1"
}

# Hintergrund: dunkler Verlauf mit den drei Lichtflecken des Wallpapers
svg background.png 1920 1200 <<'EOF'
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1920 1200">
  <defs>
    <linearGradient id="base" x1="0" y1="0" x2="0.45" y2="1">
      <stop offset="0" stop-color="#080b18"/>
      <stop offset="0.55" stop-color="#0c1226"/>
      <stop offset="1" stop-color="#130d26"/>
    </linearGradient>
    <radialGradient id="a" gradientUnits="userSpaceOnUse" cx="150" cy="-120" r="1000">
      <stop offset="0" stop-color="#6366f1" stop-opacity="0.42"/><stop offset="1" stop-color="#6366f1" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="b" gradientUnits="userSpaceOnUse" cx="2020" cy="100" r="900">
      <stop offset="0" stop-color="#22d3ee" stop-opacity="0.22"/><stop offset="1" stop-color="#22d3ee" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="c" gradientUnits="userSpaceOnUse" cx="1340" cy="1320" r="900">
      <stop offset="0" stop-color="#e879f9" stop-opacity="0.26"/><stop offset="1" stop-color="#e879f9" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="1920" height="1200" fill="url(#base)"/>
  <rect width="1920" height="1200" fill="url(#a)"/>
  <rect width="1920" height="1200" fill="url(#b)"/>
  <rect width="1920" height="1200" fill="url(#c)"/>
</svg>
EOF

# Logo (wie frontend/public/favicon.svg)
svg logo.png 128 128 <<'EOF'
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
  <defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
    <stop offset="0" stop-color="#6366f1"/><stop offset="1" stop-color="#e879f9"/>
  </linearGradient></defs>
  <rect width="64" height="64" rx="16" fill="url(#g)"/>
  <g fill="none" stroke="#fff" stroke-width="3.5" stroke-linejoin="round">
    <rect x="14" y="14" width="36" height="15" rx="4"/><rect x="14" y="35" width="36" height="15" rx="4"/>
  </g>
  <g fill="#fff"><circle cx="21" cy="21.5" r="2.2"/><circle cx="21" cy="42.5" r="2.2"/></g>
</svg>
EOF

# Markierter Menüeintrag: Kapsel aus linker Kappe (w), Mittelstück (c) und rechter Kappe (e)
pill() { # pill <ausgabe> <viewBox-x> <breite>
	svg "$1" "$3" 48 <<EOF
<svg xmlns="http://www.w3.org/2000/svg" width="$3" height="48" viewBox="$2 0 $3 48">
  <rect x="1" y="1" width="94" height="46" rx="23" fill="#6366f1" fill-opacity="0.38"
        stroke="#818cf8" stroke-opacity="0.75" stroke-width="2"/>
</svg>
EOF
}
pill select_w.png 0 24
pill select_c.png 40 4
pill select_e.png 72 24

# Countdown-Balken: Verlauf wie das Logo plus Cyan, dunkle Spur
svg progress_hl_c.png 256 8 <<'EOF'
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 8">
  <defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="0">
    <stop offset="0" stop-color="#6366f1"/><stop offset="0.55" stop-color="#22d3ee"/><stop offset="1" stop-color="#e879f9"/>
  </linearGradient></defs>
  <rect width="256" height="8" fill="url(#g)"/>
</svg>
EOF
svg progress_bg_c.png 4 8 <<'EOF'
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 8"><rect width="4" height="8" fill="#ffffff" fill-opacity="0.10"/></svg>
EOF
# Syslinux-Hintergrund (BIOS-Start, 640x480): gleicher Verlauf, Logo und Name fest im Bild,
# das Menü selbst legt isolinux/stdmenu.cfg darüber.
svg splash.png 640 480 <<'EOF2'
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 480">
  <defs>
    <linearGradient id="base" x1="0" y1="0" x2="0.45" y2="1">
      <stop offset="0" stop-color="#080b18"/><stop offset="0.55" stop-color="#0c1226"/><stop offset="1" stop-color="#130d26"/>
    </linearGradient>
    <radialGradient id="a" gradientUnits="userSpaceOnUse" cx="50" cy="-40" r="340">
      <stop offset="0" stop-color="#6366f1" stop-opacity="0.42"/><stop offset="1" stop-color="#6366f1" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="b" gradientUnits="userSpaceOnUse" cx="670" cy="30" r="300">
      <stop offset="0" stop-color="#22d3ee" stop-opacity="0.22"/><stop offset="1" stop-color="#22d3ee" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="c" gradientUnits="userSpaceOnUse" cx="450" cy="440" r="300">
      <stop offset="0" stop-color="#e879f9" stop-opacity="0.26"/><stop offset="1" stop-color="#e879f9" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0" stop-color="#6366f1"/><stop offset="1" stop-color="#e879f9"/>
    </linearGradient>
  </defs>
  <rect width="640" height="480" fill="url(#base)"/>
  <rect width="640" height="480" fill="url(#a)"/><rect width="640" height="480" fill="url(#b)"/><rect width="640" height="480" fill="url(#c)"/>
  <g transform="translate(288 24) scale(1)">
    <svg width="64" height="64" viewBox="0 0 64 64">
      <rect width="64" height="64" rx="16" fill="url(#g)"/>
      <g fill="none" stroke="#fff" stroke-width="3.5" stroke-linejoin="round">
        <rect x="14" y="14" width="36" height="15" rx="4"/><rect x="14" y="35" width="36" height="15" rx="4"/>
      </g>
      <g fill="#fff"><circle cx="21" cy="21.5" r="2.2"/><circle cx="21" cy="42.5" r="2.2"/></g>
    </svg>
  </g>
  <text x="320" y="128" text-anchor="middle" font-family="DejaVu Sans, Helvetica, Arial, sans-serif" font-weight="bold" font-size="30" fill="#f1f4ff">BetterNAS</text>
  <text x="320" y="152" text-anchor="middle" font-family="DejaVu Sans, Helvetica, Arial, sans-serif" font-size="14" fill="#9aa6d4">Installation</text>
</svg>
EOF2

echo "Fertig."

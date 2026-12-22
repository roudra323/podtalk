# Podtalk brand

The Podtalk logo is a speech bubble holding a terminal prompt: you talk, Podtalk runs the command.

## Files

| File | Use |
| --- | --- |
| `podtalk-logo.svg` | mark and wordmark, for light backgrounds (README, docs) |
| `podtalk-logo-dark.svg` | mark and wordmark, for dark backgrounds |
| `podtalk-mark.svg` | mark only, for light backgrounds |
| `podtalk-mark-dark.svg` | mark only, for dark backgrounds |
| `favicon.svg` | browser tab icon; switches to the dark version in dark mode |
| `favicon.ico` | 16, 32 and 48 px fallback favicon |
| `apple-touch-icon.png` | 180 px home screen icon |
| `icon-192.png`, `icon-512.png` | web app manifest icons |
| `social-preview.png` | 1280 × 640 image for the GitHub repository's social preview |

Copy the favicon and icon files into `web/public/` when the web UI is created in milestone M0; Vite copies them into `web/dist`, which is embedded in the binary.

## Colours

| Name | Hex |
| --- | --- |
| Ink (bubble, wordmark) | `#111827` |
| Prompt cursor on ink | `#60A5FA` |
| Accent (cursor on white bubble) | `#1D4ED8` |
| Dark background | `#0D1117` |

## Type

The wordmark is "podtalk" in Space Grotesk (Bold "pod", Medium "talk"), converted to outlines so it renders without the font. Space Grotesk is licensed under the SIL Open Font License 1.1.

## Rules

- Keep clear space around the logo of at least the height of the prompt cursor's gap (about a quarter of the mark's height).
- Smallest size: 16 px for the mark, 96 px wide for the mark and wordmark.
- Do not recolour, stretch, rotate, outline or add effects to the logo.
- Use the dark versions on dark or busy backgrounds.
- The logo is original and not derived from the Docker or Kubernetes logos. Do not combine it with other projects' logos in a way that suggests endorsement.

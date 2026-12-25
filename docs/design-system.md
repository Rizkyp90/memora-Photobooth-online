# Memora design system

Tokens live in `frontend/src/app.css` under `@theme`.

## Color
cream #FFF9F5 (page) · pink #F8C9D8 · blush #FFE4EC · lavender #DCCBFA · butter #FFE49A · mint #D8EBDD · peach #FFDCCB
plum #392936 (text) · plum-soft #6A5A68 (secondary text, about 6:1 on cream) · mauve #827783 (captions and disabled items only) · line #F0E2E7 · rose #D9638B (focus ring) · danger #B3324F

The brief lists #827783 as secondary text. It measures about 4:1 on cream, so body copy uses plum-soft instead.

## Type
Display: Nunito Variable, weights 800 and 900. Body: Plus Jakarta Sans Variable. Handwritten captions: Caveat 500 and 700, used only for scrapbook captions. Fonts are self hosted through Fontsource, so no request leaves the site.

## Shape and depth
Radius: 8px (small), 14px (controls), 22px (panels). Round-full only for avatars and step numbers.
Shadows: `paper` for resting items, `lift` for the polaroid. Nothing else.

## Components
`.btn`, `.btn-plum`, `.btn-ghost`, `.washi` tape. Focus is a 3px rose outline on `:focus-visible`. Reduced motion is respected globally.

## Breakpoints
Tailwind defaults: sm 640, md 768, lg 1024, xl 1280. The scrapbook look lives in public creative pages. The admin stays plain and neutral.

## Copy rules
No dash punctuation in UI text. Sentence case. Buttons name the action.

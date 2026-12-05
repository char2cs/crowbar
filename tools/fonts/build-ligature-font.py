#!/usr/bin/env python3
import argparse
import io
import re
import sys

import uharfbuzz as hb
from fontTools import subset
from fontTools.feaLib.builder import addOpenTypeFeaturesFromString
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

FAMILY = "Crowbar Ligatures"
POSTSCRIPT_NAME = "CrowbarLigatures-Regular"

ARROW_BEARING = 0.08
RELATION_BEARING = 0.06
SIGN_BEARING = 0.05

LIGATURES = [
    ("(tm)", "™", SIGN_BEARING),
    ("<=>", "⇔", ARROW_BEARING),
    ("<->", "↔", ARROW_BEARING),
    ("-->", "⟶", ARROW_BEARING),
    ("==>", "⟹", ARROW_BEARING),
    ("|->", "↦", ARROW_BEARING),
    ("(c)", "©", SIGN_BEARING),
    ("...", "…", RELATION_BEARING),
    ("->", "→", ARROW_BEARING),
    ("<-", "←", ARROW_BEARING),
    ("=>", "⇒", ARROW_BEARING),
    ("!=", "≠", RELATION_BEARING),
    (">=", "≥", RELATION_BEARING),
    ("<=", "≤", RELATION_BEARING),
    ("~=", "≈", RELATION_BEARING),
    ("+-", "±", RELATION_BEARING),
]

PRECEDENCE_CASES = [
    "<=>",
    "<=>>",
    "<->",
    "-->",
    "--->",
    "==>",
    "|->",
    "<-->",
    "->->",
    "<=<=",
    "a -> b",
    "x...y",
    "(tm)(c)",
    "!==",
]

TEXT_ONLY = {"™"}


def parse_args():
    parser = argparse.ArgumentParser(
        description=(
            "Build the display-only ligature font the panes use for typographic substitutions, "
            "then shape every sequence with HarfBuzz and fail on any mismatch."
        ),
        epilog=(
            "example: build-ligature-font.py --math NotoSansMath-Regular.ttf "
            "--text 'NotoSans[wdth,wght].ttf' --metrics app/panes/public/fonts/CalSansUI.woff2 "
            "--out app/panes/public/fonts/CrowbarLigatures.woff2"
        ),
    )
    parser.add_argument("--math", required=True, help="Noto Sans Math Regular (OFL), source of the arrows and maths glyphs")
    parser.add_argument("--text", required=True, help="Noto Sans variable font (OFL), source of the trademark sign")
    parser.add_argument("--metrics", required=True, help="the UI font whose vertical metrics the line box must keep")
    parser.add_argument("--out", required=True, help="the woff2 file to write")
    return parser.parse_args()


def required_codepoints():
    inputs = {ord(ch) for source, _, _ in LIGATURES for ch in source}
    outputs = {ord(target) for _, target, _ in LIGATURES if target not in TEXT_ONLY}
    return sorted(inputs | outputs)


def subset_math(path):
    font = TTFont(path, recalcTimestamp=False)
    options = subset.Options()
    options.layout_features = []
    options.drop_tables += ["MATH", "GSUB", "GPOS", "GDEF"]
    options.hinting = False
    options.notdef_outline = True
    options.name_IDs = ["*"]
    subsetter = subset.Subsetter(options)
    subsetter.populate(unicodes=required_codepoints())
    subsetter.subset(font)
    return font


def text_glyph(path, codepoint, upm):
    font = instancer.instantiateVariableFont(TTFont(path), {"wght": 400, "wdth": 100})
    if font["head"].unitsPerEm != upm:
        sys.exit("the text font must share the maths font's units per em")
    name = font.getBestCmap()[codepoint]
    glyph_set = font.getGlyphSet()
    recording = DecomposingRecordingPen(glyph_set)
    glyph_set[name].draw(recording)
    pen = TTGlyphPen(None)
    recording.replay(pen)
    return pen.glyph()


def add_glyph(font, codepoint, glyph):
    name = f"uni{codepoint:04X}"
    font.setGlyphOrder(font.getGlyphOrder() + [name])
    font["glyf"][name] = glyph
    font["hmtx"][name] = (0, 0)
    for table in font["cmap"].tables:
        if table.isUnicode():
            table.cmap[codepoint] = name


def centre_ink(font, name, bearing):
    glyph_set = font.getGlyphSet()
    recording = DecomposingRecordingPen(glyph_set)
    glyph_set[name].draw(recording)
    bounds = BoundsPen(None)
    recording.replay(bounds)
    x_min, _, x_max, _ = bounds.bounds
    pen = TTGlyphPen(None)
    recording.replay(TransformPen(pen, (1, 0, 0, 1, bearing - x_min, 0)))
    glyph = pen.glyph()
    glyph.recalcBounds(font["glyf"])
    font["glyf"][name] = glyph
    font["hmtx"][name] = (x_max - x_min + 2 * bearing, bearing)


def set_side_bearings(font):
    cmap = font.getBestCmap()
    upm = font["head"].unitsPerEm
    for _, target, bearing in LIGATURES:
        centre_ink(font, cmap[ord(target)], round(bearing * upm))


def feature_source(font):
    cmap = font.getBestCmap()
    rules = "\n".join(
        f"    sub {' '.join(cmap[ord(ch)] for ch in source)} by {cmap[ord(target)]};"
        for source, target, _ in LIGATURES
    )
    return (
        "languagesystem DFLT dflt;\nlanguagesystem latn dflt;\n"
        f"lookup TYPOGRAPHIC {{\n{rules}\n}} TYPOGRAPHIC;\n"
        "feature liga { lookup TYPOGRAPHIC; } liga;\n"
        "feature calt { lookup TYPOGRAPHIC; } calt;\n"
    )


def copy_vertical_metrics(font, path):
    source = TTFont(path)
    scale = font["head"].unitsPerEm / source["head"].unitsPerEm
    ascent = round(source["hhea"].ascent * scale)
    descent = round(source["hhea"].descent * scale)
    line_gap = round(source["hhea"].lineGap * scale)
    font["hhea"].ascent, font["hhea"].descent, font["hhea"].lineGap = ascent, descent, line_gap
    os2 = font["OS/2"]
    os2.sTypoAscender, os2.sTypoDescender, os2.sTypoLineGap = ascent, descent, line_gap
    os2.usWinAscent, os2.usWinDescent = ascent, -descent
    os2.fsSelection |= 1 << 7
    os2.fsType = 0


def rename(font, text_path):
    text_copyright = TTFont(text_path)["name"].getDebugName(0)
    copyright_line = f"{font['name'].getDebugName(0)} {text_copyright}"
    licence = font["name"].getDebugName(13)
    licence_url = font["name"].getDebugName(14)
    table = font["name"]
    table.names = []
    for name_id, value in [
        (0, copyright_line),
        (1, FAMILY),
        (2, "Regular"),
        (3, f"{POSTSCRIPT_NAME};built from Noto Sans Math and Noto Sans"),
        (4, f"{FAMILY} Regular"),
        (5, "Version 1.000"),
        (6, POSTSCRIPT_NAME),
        (13, licence),
        (14, licence_url),
    ]:
        table.setName(value, name_id, 3, 1, 0x409)


def expected_glyphs(font, text):
    cmap = font.getBestCmap()
    pattern = re.compile("|".join(re.escape(source) for source, _, _ in LIGATURES))
    targets = {source: target for source, target, _ in LIGATURES}
    glyphs = []
    position = 0
    for match in pattern.finditer(text):
        glyphs += [cmap.get(ord(ch), ".notdef") for ch in text[position : match.start()]]
        glyphs.append(cmap[ord(targets[match.group()])])
        position = match.end()
    return glyphs + [cmap.get(ord(ch), ".notdef") for ch in text[position:]]


def shaped_glyphs(data, font, text, features):
    face = hb.Face(data)
    hb_font = hb.Font(face)
    buffer = hb.Buffer()
    buffer.add_str(text)
    buffer.guess_segment_properties()
    hb.shape(hb_font, buffer, features)
    order = font.getGlyphOrder()
    return [order[info.codepoint] for info in buffer.glyph_infos]


def verify(data, font):
    sources = [source for source, _, _ in LIGATURES] + PRECEDENCE_CASES
    feature_sets = [("default", {}), ("liga only", {"calt": False}), ("calt only", {"liga": False})]
    failures = 0
    for text in sources:
        want = expected_glyphs(font, text)
        for label, features in feature_sets:
            got = shaped_glyphs(data, font, text, features)
            if got != want:
                failures += 1
                print(f"FAIL {text!r} [{label}]: got {got}, want {want}")
        print(f"ok   {text!r} -> {' '.join(want)}")
    return failures


def verify_metrics(data, font):
    hb_font = hb.Font(hb.Face(data))
    upm = font["head"].unitsPerEm
    failures = 0
    for source, target, bearing in LIGATURES:
        buffer = hb.Buffer()
        buffer.add_str(source)
        buffer.guess_segment_properties()
        hb.shape(hb_font, buffer, {})
        advance = buffer.glyph_positions[0].x_advance
        extents = hb_font.get_glyph_extents(buffer.glyph_infos[0].codepoint)
        left = extents.x_bearing
        right = advance - extents.x_bearing - extents.width
        line = (
            f"{source!r:7} {target} advance {advance / upm:.3f}em "
            f"ink [{left / upm:.3f}, {(left + extents.width) / upm:.3f}] "
            f"bearings {left / upm:.3f}/{right / upm:.3f}"
        )
        if len(buffer.glyph_infos) != 1 or left != right or left != round(bearing * upm):
            failures += 1
            line = f"FAIL {line}"
        print(line)
    return failures


def main():
    args = parse_args()
    font = subset_math(args.math)
    add_glyph(font, 0x2122, text_glyph(args.text, 0x2122, font["head"].unitsPerEm))
    set_side_bearings(font)
    addOpenTypeFeaturesFromString(font, feature_source(font))
    copy_vertical_metrics(font, args.metrics)
    rename(font, args.text)
    font["post"].formatType = 3.0
    font.flavor = "woff2"
    buffer = io.BytesIO()
    font.save(buffer)
    data = buffer.getvalue()
    shaped = TTFont(io.BytesIO(data))
    shaped.flavor = None
    plain = io.BytesIO()
    shaped.save(plain)
    if verify(plain.getvalue(), font) + verify_metrics(plain.getvalue(), font):
        sys.exit("shaping verification failed; nothing written")
    with open(args.out, "wb") as out:
        out.write(data)
    print(f"wrote {args.out} ({len(data)} bytes, {len(font.getGlyphOrder())} glyphs)")


if __name__ == "__main__":
    main()

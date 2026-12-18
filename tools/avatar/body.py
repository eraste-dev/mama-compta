"""Buste : blazer marine, chemise, cou, bras posés sur le bureau, mains avec doigts."""
from geometry import blob, place, tube


def _arm(side: int):
    s = side
    shoulder, elbow, wrist = (s * 0.9, 0.55, 0.72), (s * 1.0, 0.22, 0.3), (s * 0.62, -0.28, 0.14)
    parts = [("arm", place(blob(0.23, 0.23, 0.23), shoulder), "navy"),
             ("arm", place(tube(shoulder, elbow, 0.21, 0.19, 24, 4)), "navy"),
             ("arm", place(blob(0.2, 0.2, 0.2), elbow), "navy"),
             ("arm", place(tube(elbow, wrist, 0.19, 0.15, 24, 5)), "navy"),
             ("arm", place(blob(0.15, 0.15, 0.15), wrist), "navy"),
             ("cuff", place(tube(wrist, (s * 0.6, -0.34, 0.1), 0.152, 0.152, 24, 1)), "shirt"),
             ("hand", place(blob(0.14, 0.17, 0.05, 0.8), (s * 0.6, -0.5, 0.06)), "skinHand")]
    for k, dx in enumerate((-0.095, -0.032, 0.032, 0.095)):
        length = (0.2, 0.25, 0.24, 0.19)[k]
        x = s * 0.6 + dx
        parts.append(("hand", place(tube((x, -0.6, 0.05), (x + dx * 0.15, -0.6 - length, 0.045), 0.04, 0.034, 12, 3)), "skinHand"))
        parts.append(("hand", place(blob(0.034, 0.034, 0.03), (x + dx * 0.15, -0.6 - length, 0.045)), "skinHand"))
    thumb_start, thumb_end = (s * 0.6 - s * 0.14, -0.45, 0.06), (s * 0.6 - s * 0.24, -0.62, 0.05)
    parts.append(("hand", place(tube(thumb_start, thumb_end, 0.045, 0.036, 12, 3)), "skinHand"))
    parts.append(("hand", place(blob(0.036, 0.036, 0.03), thumb_end), "skinHand"))
    return parts


def body_parts():
    """Toutes les formes du buste (une seule maille, matières multiples)."""
    parts = [("torso", place(blob(0.95, 0.55, 0.85, 0.75, 36, 22), (0, 0.55, 0.25)), "navy"),
             ("neck", place(tube((0, 0.55, 0.9), (0, 0.55, 1.32), 0.2, 0.18, 20, 3)), "skinDark"),
             ("shirt", place(blob(0.2, 0.05, 0.42, 0.8), (0, 0.01, 0.72)), "shirt"),
             ("collar", place(blob(0.15, 0.06, 0.07, 0.8), (-0.14, 0.02, 1.1), (0, 0.3, 0.5)), "shirt"),
             ("collar", place(blob(0.15, 0.06, 0.07, 0.8), (0.14, 0.02, 1.1), (0, -0.3, -0.5)), "shirt")]
    parts.append(("button", place(blob(0.045, 0.02, 0.045), (0, -0.03, 0.14)), "gold"))
    for s in (-1, 1):
        parts.append(("pocket", place(blob(0.17, 0.03, 0.035, 0.3), (s * 0.55, -0.025, 0.22), (0, 0, s * -0.08)), "navyDark"))
        parts.append(("lapel", place(blob(0.11, 0.05, 0.4, 0.6), (s * 0.27, -0.01, 0.7), (0, s * 0.3, 0)), "navyDark"))
        parts += _arm(s)
    return parts

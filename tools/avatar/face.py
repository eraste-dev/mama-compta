"""Tête du personnage : visage modelé, yeux, sourcils, lèvres, cheveux, lunettes, avec les
expressions (shape keys) utilisées par l'animation : jawOpen, mouthSmileLeft/Right,
eyeBlinkLeft/Right, eyeWideLeft/Right, browInnerUp (noms ARKit).

Repère local de la tête (rayon 1) : x droite, y arrière, z haut ; le visage regarde -Y.
"""
import math

from mathutils import Vector

from geometry import blob, keep_faces, place, torus, tube
from meshing import add_key, indices, make_object, scaled_about, set_basis

EYE_X, EYE_Z = 0.36, 0.14


def _head_shape():
    """Sphère déformée : mâchoire plus étroite, nez, joues pleines."""
    verts, faces = blob(0.92, 0.95, 1.0, 1.0, 48, 32)
    out = []
    for v in verts:
        x, y, z = v
        if z < 0:
            x *= 1 + 0.2 * z
            y *= 1 + 0.06 * z
        if y < 0:
            nose = math.exp(-((x / 0.15) ** 2 + ((z + 0.1) / 0.2) ** 2))
            cheek = math.exp(-(((abs(x) - 0.5) / 0.25) ** 2 + ((z + 0.22) / 0.25) ** 2))
            y -= 0.14 * nose + 0.04 * cheek
            x *= 1 + 0.05 * cheek
        out.append(Vector((x, y, z)))
    return out, faces


def _front(head_verts, x: float, z: float) -> float:
    near = sorted((v for v in head_verts if v.y < 0), key=lambda v: (v.x - x) ** 2 + (v.z - z) ** 2)[:4]
    return sum(v.y for v in near) / len(near)


def _eye_parts(side: int, fy: float):
    cx, cy = side * EYE_X, fy + 0.09
    tag = "eyeL" if side > 0 else "eyeR"
    return [
        (tag, place(blob(0.15, 0.15, 0.15), (cx, cy, EYE_Z)), "eyeWhite"),
        (tag, place(blob(0.088, 0.034, 0.088), (cx, cy - 0.12, EYE_Z)), "irisRing"),
        (tag, place(blob(0.066, 0.034, 0.066), (cx, cy - 0.128, EYE_Z)), "iris"),
        ("lash", place(blob(0.14, 0.02, 0.022), (cx, cy - 0.095, EYE_Z + 0.108), (0, -side * 0.18, 0)), "brow"),
        (tag, place(blob(0.05, 0.02, 0.05), (cx, cy - 0.152, EYE_Z)), "pupil"),
        (tag, place(blob(0.022, 0.01, 0.022), (cx + 0.035, cy - 0.168, EYE_Z + 0.045)), "spark"),
        ("lidL" if side > 0 else "lidR", place(blob(0.158, 0.158, 0.158), (cx, cy, EYE_Z)), "skin"),
    ]


def _expressions(face, ranges, head_n: int, fy_mouth: float):
    """Fabrique les expressions en déplaçant des groupes de sommets."""
    orig = {v.index: v.co.copy() for v in face.data.vertices}
    mouth_c = Vector((0, fy_mouth, -0.4))
    lips, inner = indices(ranges, "lips"), indices(ranges, "mouth", "teeth")
    heads = set(range(head_n))

    def rest_smile(co):
        """Léger sourire au repos : les coins montent un peu."""
        return co + Vector((0, 0, 0.045 * (abs(co.x) / 0.19) ** 2))

    def squash(i, co):
        if i in lips:
            return rest_smile(scaled_about(co, mouth_c, (1, 1, 0.3)))
        if i in inner:
            return rest_smile(scaled_about(co, mouth_c, (1, 1, 0.05)))
        for tag, side in (("lidL", 1), ("lidR", -1)):
            if i in indices(ranges, tag):
                c = Vector((side * EYE_X, orig[i].y, EYE_Z))
                return Vector((co.x, co.y + 0.35, EYE_Z + 0.2 + (co.z - EYE_Z) * 0.1))
        return co

    set_basis(face, squash)

    def jaw(i, co):
        if i in lips or i in inner:
            return orig[i] + Vector((0, 0, -0.05))
        if i in heads and co.y < 0.1 and co.z < -0.25:
            w = min(1.0, (-0.25 - co.z) / 0.35) * max(0.0, 1 - abs(co.x) / 0.85)
            return co + Vector((0, 0, -0.07 * w))
        return co
    add_key(face, "jawOpen", jaw)

    def smile(sign):
        def fn(i, co):
            if i in lips or i in inner:
                w = min(1.0, max(0.0, 0.5 + sign * co.x / 0.12))
                return co + Vector((sign * 0.02 * w, 0, 0.075 * w * (abs(co.x) / 0.19) ** 2))
            return co
        return fn
    add_key(face, "mouthSmileLeft", smile(1))
    add_key(face, "mouthSmileRight", smile(-1))

    for tag, name in (("lidL", "eyeBlinkLeft"), ("lidR", "eyeBlinkRight")):
        ids = indices(ranges, tag)
        add_key(face, name, lambda i, co, ids=ids: orig[i] if i in ids else co)
    for tag, name, side in (("eyeL", "eyeWideLeft", 1), ("eyeR", "eyeWideRight", -1)):
        ids = indices(ranges, tag)
        add_key(face, name, lambda i, co, ids=ids, s=side: scaled_about(co, Vector((s * EYE_X, co.y, EYE_Z)), (1.12, 1.0, 1.12)) if i in ids else co)
    brows = indices(ranges, "browL", "browR")
    add_key(face, "browInnerUp", lambda i, co: co + Vector((0, 0, 0.08 * min(1.0, max(0.0, (0.55 - abs(co.x)) / 0.3)))) if i in brows else co)


def build_face(head_empty):
    """Visage complet (une seule maille, plusieurs matières) + expressions."""
    head = _head_shape()
    hv = head[0]
    fy = lambda x, z: _front(hv, x, z)  # noqa: E731
    parts = [("head", head, "skin")]
    for side in (1, -1):
        parts += _eye_parts(side, fy(side * EYE_X, EYE_Z))
        parts.append(("browL" if side > 0 else "browR",
                      place(blob(0.17, 0.028, 0.03), (side * EYE_X, fy(side * EYE_X, 0.45) + 0.03, 0.45), (0, side * 0.2, 0)), "brow"))
        parts.append(("ear", place(blob(0.09, 0.05, 0.13), (side * 0.95, 0.05, -0.02), (0, 0, side * 0.2)), "skin"))
    my = fy(0, -0.4)
    parts.append(("lips", place(torus(0.15, 0.045), (0, my + 0.02, -0.4), (math.pi / 2, 0, 0), (1.3, 0.75, 1)), "lip"))
    parts.append(("mouth", place(blob(0.16, 0.02, 0.1), (0, my - 0.005, -0.4)), "pupil"))
    parts.append(("teeth", place(blob(0.11, 0.012, 0.028), (0, my - 0.014, -0.4 + 0.05)), "eyeWhite"))
    for side in (1, -1):
        parts.append(("nostril", place(blob(0.028, 0.02, 0.014), (side * 0.075, fy(side * 0.075, -0.19) - 0.004, -0.19)), "pupil"))
    face, ranges = make_object("Face", parts, head_empty)
    _expressions(face, ranges, len(hv), my)
    return face, hv, fy


def build_hair_and_glasses(head_empty, fy):
    """Cheveux (calotte + chignon + tresses enroulées), lunettes et créoles dorées."""
    cap = keep_faces(blob(1.06, 1.08, 1.04, 1.0, 48, 32),
                     lambda c: c.z > (0.55 if c.y < -0.25 else 0.55 - 1.2 * (c.y + 0.25)))
    hair = [("cap", cap, "hair"), ("bun", place(blob(0.3, 0.3, 0.27), (0, 0.3, 1.14)), "hair")]
    for k in range(3):
        hair.append(("braid", place(torus(0.3, 0.055, 32, 10), (0, 0.3, 1.14), (0.5 * k + 0.2, 0.7 * k, 0.4 * k)), "hair"))
    make_object("Hair", hair, head_empty)
    acc = []
    for side in (1, -1):
        y = fy(side * EYE_X, EYE_Z) + 0.09 - 0.17
        acc.append(("ring", place(torus(0.2, 0.024), (side * EYE_X, y, EYE_Z), (math.pi / 2, 0, 0)), "gold"))
        acc.append(("arm", place(tube((side * 0.56, y + 0.05, EYE_Z + 0.02), (side * 0.97, 0.0, 0.08), 0.02, 0.02, 10, 6)), "gold"))
        acc.append(("hoop", place(torus(0.1, 0.016, 28, 8), (side * 0.97, 0.05, -0.27), (0, math.pi / 2, 0)), "gold"))
    acc.append(("bridge", place(tube((-0.16, y, EYE_Z + 0.04), (0.16, y, EYE_Z + 0.04), 0.02, 0.02, 10, 6)), "gold"))
    make_object("Accessories", acc, head_empty)

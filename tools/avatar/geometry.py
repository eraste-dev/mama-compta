"""Générateurs de formes (sphère, tore, tube) en listes de sommets et de faces.

Pourquoi : on n'utilise pas bpy.ops, donc l'ordre des sommets est connu et stable. C'est
indispensable pour fabriquer ensuite les expressions du visage (shape keys) sommet par sommet.
Une forme = (sommets: list[Vector], faces: list[tuple[int, ...]]).
"""
import math
from mathutils import Euler, Matrix, Quaternion, Vector

Shape = tuple[list[Vector], list[tuple[int, ...]]]


def _pw(value: float, exponent: float) -> float:
    """Puissance signée (pour les formes à angles arrondis)."""
    return math.copysign(abs(value) ** exponent, value)


def blob(sx: float, sy: float, sz: float, roundness: float = 1.0, nu: int = 20, nv: int = 12) -> Shape:
    """Superellipsoïde : roundness=1 sphère, ~0.2 boîte aux coins arrondis."""
    verts: list[Vector] = [Vector((0, 0, -sz))]
    for j in range(1, nv):
        v = -math.pi / 2 + math.pi * j / nv
        for i in range(nu):
            u = 2 * math.pi * i / nu
            cv, sv = _pw(math.cos(v), roundness), _pw(math.sin(v), roundness)
            verts.append(Vector((sx * cv * _pw(math.cos(u), roundness), sy * cv * _pw(math.sin(u), roundness), sz * sv)))
    verts.append(Vector((0, 0, sz)))
    top = len(verts) - 1
    faces: list[tuple[int, ...]] = []
    for i in range(nu):
        n = (i + 1) % nu
        faces.append((0, 1 + n, 1 + i))
        faces.append((top, 1 + (nv - 2) * nu + i, 1 + (nv - 2) * nu + n))
        for j in range(nv - 2):
            a, b = 1 + j * nu, 1 + (j + 1) * nu
            faces.append((a + i, a + n, b + n, b + i))
    return verts, faces


def torus(major: float, minor: float, nu: int = 28, nv: int = 8) -> Shape:
    """Anneau couché dans le plan XY (axe Z)."""
    verts = [Vector(((major + minor * math.cos(2 * math.pi * j / nv)) * math.cos(2 * math.pi * i / nu),
                     (major + minor * math.cos(2 * math.pi * j / nv)) * math.sin(2 * math.pi * i / nu),
                     minor * math.sin(2 * math.pi * j / nv))) for i in range(nu) for j in range(nv)]
    faces = [(i * nv + j, ((i + 1) % nu) * nv + j, ((i + 1) % nu) * nv + (j + 1) % nv, i * nv + (j + 1) % nv)
             for i in range(nu) for j in range(nv)]
    return verts, faces


def _matrix(loc, rot, scale) -> Matrix:
    return Matrix.Translation(loc) @ Euler(rot).to_matrix().to_4x4() @ Matrix.Diagonal((*scale, 1.0))


def place(shape: Shape, loc=(0, 0, 0), rot=(0, 0, 0), scale=(1, 1, 1)) -> Shape:
    """Déplace, tourne et étire une forme (jamais d'échelle négative : elle retournerait les faces)."""
    m = _matrix(loc, rot, scale)
    return [m @ v for v in shape[0]], shape[1]


def tube(p0, p1, r0: float, r1: float, ns: int = 16, nr: int = 4) -> Shape:
    """Cylindre (rayon variable) entre deux points, extrémités ouvertes (fermées par des sphères)."""
    a, b = Vector(p0), Vector(p1)
    axis = b - a
    length = axis.length
    rot = Vector((0, 0, 1)).rotation_difference(axis).to_matrix().to_4x4()
    verts, faces = [], []
    for k in range(nr + 1):
        t = k / nr
        r = r0 + (r1 - r0) * t
        for i in range(ns):
            u = 2 * math.pi * i / ns
            verts.append(a + (rot @ Vector((r * math.cos(u), r * math.sin(u), length * t))))
    for k in range(nr):
        for i in range(ns):
            n = (i + 1) % ns
            faces.append((k * ns + i, k * ns + n, (k + 1) * ns + n, (k + 1) * ns + i))
    return verts, faces


def keep_faces(shape: Shape, predicate) -> Shape:
    """Garde seulement les faces dont le centre vérifie predicate(centre) ; réindexe les sommets."""
    verts, faces = shape
    kept = [f for f in faces if predicate(sum((verts[i] for i in f), Vector()) / len(f))]
    used = sorted({i for f in kept for i in f})
    remap = {old: new for new, old in enumerate(used)}
    return [verts[i] for i in used], [tuple(remap[i] for i in f) for f in kept]

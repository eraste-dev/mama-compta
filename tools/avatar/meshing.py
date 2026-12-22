"""Assemblage de formes en un objet Blender, et fabrication des expressions (shape keys)."""
import bpy
from mathutils import Vector

from geometry import Shape

Parts = list[tuple[str, Shape, str]]  # (étiquette, forme, nom de matière)


def make_object(name: str, parts: Parts, parent=None, smooth: bool = True):
    """Fusionne les formes en UN objet ; renvoie (objet, {étiquette: [(début, fin), ...]})."""
    verts, polys, mats, ranges = [], [], [], {}
    for tag, (vs, fs), mat in parts:
        base = len(verts)
        verts += [tuple(v) for v in vs]
        if mat not in mats:
            mats.append(mat)
        polys += [(tuple(base + i for i in f), mats.index(mat)) for f in fs]
        ranges.setdefault(tag, []).append((base, base + len(vs)))
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(verts, [], [p for p, _ in polys])
    for mat in mats:
        mesh.materials.append(bpy.data.materials[mat])
    for poly, (_, mi) in zip(mesh.polygons, polys):
        poly.material_index, poly.use_smooth = mi, smooth
    mesh.update()
    uv = mesh.uv_layers.new(name="UVMap")  # projection selon l'axe dominant de chaque face
    for poly in mesh.polygons:
        n = poly.normal
        for li in poly.loop_indices:
            co = mesh.vertices[mesh.loops[li].vertex_index].co
            if abs(n.y) >= abs(n.x) and abs(n.y) >= abs(n.z):
                uv.data[li].uv = (co.x * 0.5 + 0.5, co.z * 0.5 + 0.5)
            elif abs(n.x) >= abs(n.z):
                uv.data[li].uv = (co.y * 0.5 + 0.5, co.z * 0.5 + 0.5)
            else:
                uv.data[li].uv = (co.x * 0.5 + 0.5, co.y * 0.5 + 0.5)
    obj = bpy.data.objects.new(name, mesh)
    bpy.context.scene.collection.objects.link(obj)
    obj.parent = parent
    return obj, ranges


def indices(ranges: dict, *tags: str) -> set[int]:
    """Numéros des sommets appartenant aux étiquettes données."""
    return {i for tag in tags for a, b in ranges.get(tag, []) for i in range(a, b)}


def set_basis(obj, fn) -> None:
    """Remplace la forme de base (état « repos ») : fn(i, co) -> nouveau co."""
    for v in obj.data.vertices:
        v.co = fn(v.index, v.co.copy())


def add_key(obj, name: str, fn) -> None:
    """Ajoute une expression : fn(i, co_de_base) -> position du sommet quand la valeur vaut 1."""
    if obj.data.shape_keys is None:
        obj.shape_key_add(name="Basis")
    key = obj.shape_key_add(name=name, from_mix=False)
    key.value = 0.0  # au repos : expression éteinte
    for v in obj.data.vertices:
        key.data[v.index].co = fn(v.index, v.co.copy())


def front_y(obj, x: float, z: float, ids: set[int]) -> float:
    """Profondeur (y) de la surface avant du visage en (x, z) : sert à poser yeux, lèvres, lunettes."""
    near = sorted((v for v in (obj.data.vertices[i] for i in ids) if v.co.y < 0),
                  key=lambda v: (v.co.x - x) ** 2 + (v.co.z - z) ** 2)[:4]
    return sum(v.co.y for v in near) / len(near)


def scaled_about(co: Vector, center: Vector, factors: tuple[float, float, float]) -> Vector:
    """Étire co autour de center."""
    d = co - center
    return center + Vector((d.x * factors[0], d.y * factors[1], d.z * factors[2]))

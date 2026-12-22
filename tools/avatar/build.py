"""Construit l'avatar de Maman Compta dans Blender et l'exporte en .glb.

Usage : blender -b --python tools/avatar/build.py -- --glb sortie.glb [--png apercu.png]
Pourquoi un script : le personnage est reproductible, relu en revue de code et sans licence tierce.
"""
import math
import sys
from pathlib import Path

import bpy

sys.path.insert(0, str(Path(__file__).parent))
import body  # noqa: E402
import face  # noqa: E402
import materials  # noqa: E402
import props  # noqa: E402
from meshing import make_object  # noqa: E402

HEAD_POS, HEAD_SCALE = (0, 0.5, 1.78), 0.58


def _arg(name: str, default=None):
    args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
    return args[args.index(name) + 1] if name in args else default


def build_scene() -> None:
    bpy.ops.wm.read_factory_settings(use_empty=True)
    materials.create_all()
    make_object("Body", body.body_parts())
    head = bpy.data.objects.new("Head", None)  # nœud « Head » : l'animation le fait tourner
    bpy.context.scene.collection.objects.link(head)
    head.location, head.scale = HEAD_POS, (HEAD_SCALE,) * 3
    _, head_verts, fy = face.build_face(head)
    face.build_hair_and_glasses(head, fy)
    props.build_props()


def render(path: str) -> None:
    """Aperçu de contrôle (jamais livré)."""
    scene = bpy.context.scene
    for name in ("BLENDER_EEVEE", "BLENDER_EEVEE_NEXT", "CYCLES"):
        try:
            scene.render.engine = name
            break
        except TypeError:
            continue
    scene.render.resolution_x = scene.render.resolution_y = 900
    scene.render.filepath = path
    scene.view_settings.view_transform = "Standard"
    scene.world = bpy.data.worlds.new("w")
    scene.world.use_nodes = True
    scene.world.node_tree.nodes["Background"].inputs[0].default_value = (0.9, 0.9, 0.9, 1)
    for loc, energy, rot in (((3, -5, 5), 1.6, (0.9, 0.2, 0.5)), ((-4, -3, 3), 0.7, (1.0, 0, -0.9))):
        light = bpy.data.objects.new("sun", bpy.data.lights.new("sun", "SUN"))
        light.data.energy, light.location, light.rotation_euler = energy, loc, rot
        scene.collection.objects.link(light)
    cam = bpy.data.objects.new("cam", bpy.data.cameras.new("cam"))
    cam.data.lens = 50
    cam.location, cam.rotation_euler = (0, -7.4, 1.5), (math.radians(90), 0, 0)
    scene.collection.objects.link(cam)
    scene.camera = cam
    bpy.ops.render.render(write_still=True)


def export(path: str) -> None:
    bpy.ops.export_scene.gltf(filepath=path, export_format="GLB", export_apply=True, export_morph=True,
                              export_cameras=False, export_lights=False, export_yup=True,
                              export_draco_mesh_compression_enable=False, export_image_format="JPEG", export_jpeg_quality=82)


if __name__ == "__main__":
    build_scene()
    if _arg("--png"):
        render(_arg("--png"))
    if _arg("--glb"):
        for obj in [o for o in bpy.data.objects if o.type in {"LIGHT", "CAMERA"}]:
            bpy.data.objects.remove(obj)
        export(_arg("--glb"))

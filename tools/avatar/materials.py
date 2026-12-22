"""Matières du personnage et du décor (Principled BSDF, exportables en glTF : couleur, brillance,
métal, vernis « clearcoat », velours « sheen », lueur)."""
import bpy

# nom: (couleur, rugosité, métal, vernis, velours, lueur)
SPECS = {
    "skin": ("#7E4F33", 0.5, 0, 0.2, 0.1, None), "skinHand": ("#7E4F33", 0.5, 0, 0.2, 0.1, None), "skinDark": ("#76482E", 0.55, 0, 0.1, 0, None),
    "lip": ("#7A2E2B", 0.3, 0, 0.9, 0, None), "eyeWhite": ("#FFF8F0", 0.15, 0, 1.0, 0, None),
    "iris": ("#7A4A2A", 0.2, 0, 1.0, 0, None), "irisRing": ("#2A160D", 0.2, 0, 1.0, 0, None), "pupil": ("#150D0B", 0.2, 0, 1.0, 0, None),
    "spark": ("#FFFFFF", 0.1, 0, 0, 0, ("#FFFFFF", 4.0)), "brow": ("#1C1210", 0.7, 0, 0, 0, None),
    "hair": ("#1A0E0B", 0.6, 0, 0.2, 0, None), "navy": ("#1B2552", 0.85, 0, 0, 0, None),
    "navyDark": ("#141C42", 0.85, 0, 0, 0, None), "shirt": ("#F4EEE6", 0.7, 0, 0, 0.4, None),
    "gold": ("#E3B04B", 0.2, 1.0, 0.8, 0, None), "wood": ("#D8A468", 0.6, 0, 0.15, 0, None),
    "woodDark": ("#C08A50", 0.65, 0, 0, 0, None), "metal": ("#9AA0AD", 0.35, 0.6, 0.2, 0, None),
    "black": ("#2B2F3A", 0.5, 0, 0.1, 0, None), "key": ("#5A5F6E", 0.5, 0, 0, 0, None),
    "keyHot": ("#E8694B", 0.5, 0, 0, 0, None), "orange": ("#E86F2C", 0.5, 0, 0.3, 0, None),
    "mug": ("#5B4238", 0.3, 0, 0.8, 0, None), "white": ("#FFFFFF", 0.25, 0, 0.8, 0, None),
    "leaf": ("#2F7A4C", 0.5, 0, 0.3, 0, None), "leaf2": ("#3F8F5A", 0.5, 0, 0.3, 0, None),
    "pot": ("#E8E1D6", 0.6, 0, 0.2, 0, None), "frame": ("#EFE6D2", 0.6, 0, 0, 0, None),
    "glass": ("#CFEBFF", 0.2, 0, 0, 0, ("#CFEBFF", 1.0)), "red": ("#C4432B", 0.55, 0, 0.2, 0, None),
    "blue": ("#2F4A8A", 0.55, 0, 0.2, 0, None), "cream": ("#F2E8D8", 0.6, 0, 0, 0, None),
    "screen": ("#C9D7C0", 0.4, 0, 0, 0, None),
}


def _linear(hex_color: str) -> tuple[float, float, float, float]:
    """#RRGGBB (sRGB) -> couleur linéaire attendue par Blender."""
    channels = [int(hex_color[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    lin = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in channels]
    return (*lin, 1.0)


def _set(node, names, value) -> None:
    for name in names:
        if name in node.inputs:
            node.inputs[name].default_value = value
            return


TEXTURED = {"skin": "skin", "navy": "twill", "hair": "hair", "wood": "wood"}  # matière -> générateur


def _image(name: str, base_hex: str):
    """Image peinte par code, empaquetée dans le fichier Blender."""
    import textures
    px = textures.GENERATORS[name](base_hex)
    img = bpy.data.images.new(f"tex_{name}", textures.SIZE, textures.SIZE)
    img.pixels = px.flatten().tolist()
    img.pack()
    return img


def create_all() -> None:
    """Crée toutes les matières dans le fichier Blender courant."""
    for name, (color, rough, metal, coat, sheen, glow) in SPECS.items():
        mat = bpy.data.materials.new(name)
        mat.use_nodes = True
        bsdf = mat.node_tree.nodes["Principled BSDF"]
        _set(bsdf, ["Base Color"], _linear(color))
        _set(bsdf, ["Roughness"], rough)
        _set(bsdf, ["Metallic"], metal)
        _set(bsdf, ["Coat Weight", "Clearcoat"], coat)
        _set(bsdf, ["Sheen Weight", "Sheen"], sheen)
        if name in TEXTURED:
            tex = mat.node_tree.nodes.new("ShaderNodeTexImage")
            tex.image = _image(TEXTURED[name], color)
            mat.node_tree.links.new(tex.outputs["Color"], bsdf.inputs["Base Color"])
        if glow:
            _set(bsdf, ["Emission Color"], _linear(glow[0]))
            _set(bsdf, ["Emission Strength"], glow[1])

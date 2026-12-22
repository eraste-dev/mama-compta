# Génération de l'avatar 3D (Blender)

Fabrique `src/frontend/public/models/avatar.glb` par script. **Documentation complète : `docs/06-regles-projet/avatar-3d.md`** (contrat avec l'application, pièges, remplacement par un artiste).

```
"C:\Program Files\Blender Foundation\Blender 5.3\blender.exe" -b --python tools/avatar/build.py -- --glb <chemin absolu .glb> --png <chemin absolu .png>
```
Les sauvegardes et aperçus sont dans `out/` (ignoré par git).

# DESIGN.md — plugin-udev: the word `udev`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the word `udev`, which this repository serves. Its rules have ids of their own, `D-UDEV-<n>`, and cite the
umbrella's ids where a general rule answers too.

**D-UDEV-1 The `udev` word gives the users of a machine access to the device nodes of its GPUs without root
rights.** `udev install` writes one udev rule file on the machine and reloads udev; `udev remove` deletes
that file and reloads udev; `udev generate` prints the rules to standard output; `udev status` says what is
missing — the GPU devices and whether the user reaches them, the user's groups, and the rules file — with
what fixes it. Writing and removing the file need the rights of a place that has them.

**D-UDEV-2 The rule file covers the DRM card nodes (`card[0-9]*`, group `render`, mode `0660`), the AMD KFD
node (`kfd`, group `render`, mode `0660`) and the VFIO group nodes (`vfio`, group `kvm`, mode `0660`).**

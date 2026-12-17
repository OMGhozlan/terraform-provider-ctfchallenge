# Instructor material — spoilers

`checkpoints/01` through `checkpoints/18` are cumulative reference configurations, not isolated learner starting points. Do **not** copy the final configuration into a blank root and expect the transition missions to pass. State is essential in missions 16–18.

The reference solutions intentionally use real HCL, not proof maps. Some named outputs/variables are canonical grading contracts; participants may vary formatting, file organization and expressions if the required feature and behavior are preserved. Probes keep the default baseline state intact.

Use `scripts/test-lab.sh` from the repository to build the provider and exercise all 18 checkpoints in a fresh temporary workshop. The script changes only its own scratch workspace, tests the learner flow in order, grades 16–18 before applying, then verifies their post-apply state and performs cleanup. Run the complete test before distributing a release. `terraform fmt` is performed on copied checkpoints before validation. The source version and checkpoint pins are checked by `python3 scripts/release.py check`.

Do not share this directory with participants until after the workshop if you want to avoid spoilers. The provider and grader source remain public by design; this is not secure competitive flag distribution.

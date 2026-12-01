import sys
sys.path.insert(0, 'D:/Sillicon Saint/AQUAS/Projects/aquas-harness/product/.tmp/case99')
from ed import edit
OLD = "- at '/slices': minItems: got 0, want 1\n"
NEW = "- at '/slices': validation failed\n  - at '/slices': minItems: got 0, want 1\n  - at '/slices': no items match contains schema\n"
for f in ['README.md','add.md','driving-case.md']:
    edit('D:/Sillicon Saint/AQUAS/Projects/aquas-harness/docs/aquas-driven-development/'+f, [(OLD, NEW)])

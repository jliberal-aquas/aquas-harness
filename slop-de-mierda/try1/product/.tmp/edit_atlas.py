import sys
sys.path.insert(0, 'product/.tmp')
from edit import edit

edit('.aquas-governance/agents/atlas.json', [
(r'''      "skills": ["orchestrate"],
      "contracts": ["plan", "task", "result"]''', r'''      "skills": ["orchestrate"],
      "contracts": ["plan", "task", "result"],
      "events": { "finish": "closing-check" }'''),
])

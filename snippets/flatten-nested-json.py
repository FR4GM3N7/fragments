import json

def flatten_object(obj, parent_key='', sep='.'):
    items = {}
    for k, v in obj.items():
        new_key = f'{parent_key}{sep}{k}' if parent_key else k
        if isinstance(v, dict):
            items.update(flatten_object(v, new_key, sep=sep))
        else:
            items[new_key] = v
    return items

# Example usage
nested_json = {
    'a': 1,
    'b': {
        'c': 2,
        'd': {
            'e': 3
        }
    }
}
flat_json = flatten_object(nested_json)
print(json.dumps(flat_json, indent=2))
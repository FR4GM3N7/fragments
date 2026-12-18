import copy

def deepClone(obj):
    return copy.deepcopy(obj)

# Example usage:
original = {'a': 1, 'b': {'c': 2}}
copy = deepClone(original)
copy['b']['c'] = 3
print(original)  # {'a': 1, 'b': {'c': 2}}
print(copy)      # {'a': 1, 'b': {'c': 3}}
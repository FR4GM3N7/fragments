def format_duration_human(duration):
    units = [('h', 3600), ('m', 60), ('s', 1)]
    result = []
    for unit, seconds in units:
        value = duration // seconds
        if value > 0:
            result.append(f'{value}{unit}')
            duration %= seconds
    if not result:
        return f'{duration}ms'
    return ' '.join(result)

# Example usage:
print(format_duration_human(9015))  # Output: '2h 30m 15s'
from datetime import datetime

def dateDiffInDays(date1, date2):
    date_format = '%Y-%m-%d'
    a = datetime.strptime(date1, date_format)
    b = datetime.strptime(date2, date_format)
    delta = b - a
    return delta.days

# Example usage:
diff = dateDiffInDays('2023-01-01', '2023-01-31')
print(diff)  # Output: 30
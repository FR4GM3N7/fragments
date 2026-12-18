from datetime import datetime, timedelta

def timeAgo(timestamp):
    now = datetime.now()
    diff = now - datetime.fromtimestamp(timestamp)
    if diff < timedelta(minutes=1):
        return 'Just now'
    elif diff < timedelta(hours=1):
        return f'{diff.seconds // 60} minutes ago'
    elif diff < timedelta(days=1):
        return f'{diff.seconds // 3600} hours ago'
    else:
        return f'{diff.days} days ago'
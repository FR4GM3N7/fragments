import locale

locale.setlocale(locale.LC_ALL, 'en_US.UTF-8')
def formatCurrency(amount):
    return locale.currency(amount, grouping=True)
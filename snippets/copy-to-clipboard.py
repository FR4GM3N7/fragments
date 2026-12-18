import pyperclip

try:
    pyperclip.copy('Your text here')
except Exception as e:
    print(f'Failed to copy to clipboard: {e}')
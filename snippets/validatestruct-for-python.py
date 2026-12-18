import re

class ValidateStruct:
    def __init__(self, data):
        self.data = data

    def validate(self):
        errors = {}
        if 'email' not in self.data:
            errors['email'] = 'Email is required'
        elif not re.match(r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$', self.data['email']):
            errors['email'] = 'Invalid email format'
        if 'name' not in self.data or len(self.data['name']) < 3:
            errors['name'] = 'Name must be at least 3 characters long'
        return errors

# Example usage
data = {'email': 'test@example.com', 'name': 'John'}
validator = ValidateStruct(data)
print(validator.validate())
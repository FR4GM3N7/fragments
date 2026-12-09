import fs from 'fs';

// Create a file
fs.writeFile('example.txt', 'Hello, world!', (err) => {
  if (err) throw err;
  console.log('File created!');
});

// Read a file
fs.readFile('example.txt', 'utf8', (err, data) => {
  if (err) throw err;
  console.log('File content:', data);
});

// Write to a file
fs.writeFile('example.txt', 'Hello, TypeScript!', (err) => {
  if (err) throw err;
  console.log('File updated!');
});

// Edit a file (append)
fs.appendFile('example.txt', '\nWelcome to file operations.', (err) => {
  if (err) throw err;
  console.log('File edited!');
});

// Delete a file
fs.unlink('example.txt', (err) => {
  if (err) throw err;
  console.log('File deleted!');
});
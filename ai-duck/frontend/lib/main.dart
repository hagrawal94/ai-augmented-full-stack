import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_markdown/flutter_markdown.dart';
import 'services/ai_service.dart';

void main() {
  runApp(const AIDuckApp());
}

class AIDuckApp extends StatelessWidget {
  const AIDuckApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'AI Rubber Duck',
      theme: ThemeData(
        brightness: Brightness.dark,
        primarySwatch: Colors.yellow,
        scaffoldBackgroundColor: const Color(0xFF1E1E1E),
        useMaterial3: true,
      ),
      home: const DuckScreen(),
    );
  }
}

class DuckScreen extends StatefulWidget {
  const DuckScreen({super.key});

  @override
  State<DuckScreen> createState() => _DuckScreenState();
}

class _DuckScreenState extends State<DuckScreen> {
  final TextEditingController _promptController = TextEditingController();
  final AIService _aiService = AIService();
  final ScrollController _scrollController = ScrollController();

  String _selectedMode = 'peer';
  final List<String> _modes = ['beginner', 'peer', 'architect'];

  String _response = '';
  bool _isThinking = false;
  bool _isStreaming = false;
  String? _error;

  void _askDuck() async {
    if (_promptController.text.trim().isEmpty) return;

    setState(() {
      _isThinking = true;
      _isStreaming = false;
      _error = null;
      _response = '';
    });

    try {
      final stream = _aiService.streamResponse(_promptController.text, _selectedMode);
      
      bool firstTokenReceived = false;
      
      await for (final token in stream) {
        if (!firstTokenReceived) {
          setState(() {
            _isThinking = false;
            _isStreaming = true;
          });
          firstTokenReceived = true;
        }

        setState(() {
          _response += token;
        });
        
        // Auto-scroll to bottom
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (_scrollController.hasClients) {
            _scrollController.jumpTo(_scrollController.position.maxScrollExtent);
          }
        });
      }
    } catch (e) {
      setState(() {
        _error = e.toString();
        _isThinking = false;
        _isStreaming = false;
      });
    } finally {
      setState(() {
        _isThinking = false;
        _isStreaming = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('AI Rubber Duck 🦆'),
        backgroundColor: Colors.transparent,
        elevation: 0,
        actions: [
          DropdownButton<String>(
            value: _selectedMode,
            dropdownColor: const Color(0xFF252526),
            style: const TextStyle(color: Colors.white),
            underline: Container(),
            icon: const Icon(Icons.arrow_drop_down, color: Colors.yellow),
            items: _modes.map((String mode) {
              return DropdownMenuItem<String>(
                value: mode,
                child: Text(
                  mode.toUpperCase(),
                  style: const TextStyle(fontWeight: FontWeight.bold),
                ),
              );
            }).toList(),
            onChanged: (String? newValue) {
              if (newValue != null) {
                setState(() {
                  _selectedMode = newValue;
                });
              }
            },
          ),
          IconButton(
            onPressed: _response.isEmpty
                ? null
                : () {
                    Clipboard.setData(ClipboardData(text: _response));
                    ScaffoldMessenger.of(context).showSnackBar(
                      const SnackBar(
                        content: Text('Response copied to clipboard!'),
                        duration: Duration(seconds: 2),
                      ),
                    );
                  },
            icon: const Icon(Icons.copy),
            tooltip: 'Copy Output',
            color: Colors.yellow,
          ),
          const SizedBox(width: 16),
        ],
      ),
      body: Column(
        children: [
          // Output Area
          Expanded(
            flex: 2,
            child: Container(
              width: double.infinity,
              padding: const EdgeInsets.all(16),
              color: const Color(0xFF252526),
              child: SingleChildScrollView(
                controller: _scrollController,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (_response.isEmpty && !_isThinking && _error == null)
                      const Text(
                        'Tell me about your bug...',
                        style: TextStyle(color: Colors.grey),
                      ),
                    if (_response.isNotEmpty)
                      MarkdownBody(
                        data: _response,
                        selectable: true,
                        styleSheet: MarkdownStyleSheet(
                          p: const TextStyle(fontSize: 16),
                          code: const TextStyle(
                            backgroundColor: Color(0xFF1E1E1E),
                            fontFamily: 'monospace',
                          ),
                        ),
                      ),
                    if (_isThinking)
                      const Padding(
                        padding: EdgeInsets.symmetric(vertical: 20),
                        child: Row(
                          children: [
                            Text(
                              'AI is thinking...',
                              style: TextStyle(
                                fontStyle: FontStyle.italic, 
                                color: Colors.yellow
                              )
                            ),
                          ],
                        ),
                      ),
                    if (_error != null)
                      Padding(
                        padding: EdgeInsets.only(top: 20),
                        child: Text(
                          'Error: $_error',
                          style: TextStyle(color: Colors.redAccent),
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ),
          
          // Input Area
          Container(
            padding: const EdgeInsets.all(16),
            decoration: const BoxDecoration(
              color: Color(0xFF1E1E1E),
              border: Border(top: BorderSide(color: Colors.grey, width: 0.2)),
            ),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                Expanded(
                  child: TextField(
                    controller: _promptController,
                    maxLines: 5,
                    minLines: 1,
                    style: const TextStyle(fontFamily: 'monospace'),
                    decoration: const InputDecoration(
                      hintText: 'Paste your code or describe the problem...',
                      border: OutlineInputBorder(),
                      contentPadding: EdgeInsets.all(12),
                    ),
                  ),
                ),
                const SizedBox(width: 12),
                IconButton(
                  onPressed: _isThinking || _isStreaming ? null : _askDuck,
                  icon: const Icon(Icons.send),
                  color: Colors.yellow,
                  tooltip: 'Ask Duck',
                  iconSize: 32,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

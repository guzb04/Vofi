package trie

import (
	"strings"
)

type TrieNode struct {
	children map[byte]*TrieNode
	isLeaf   bool
	size     int
}

func NewTrie() *TrieNode {
	tr := new(TrieNode)
	tr.children = make(map[byte]*TrieNode, 32)
	tr.isLeaf = false
	return tr

}

// inserts word into the trie, if the word is already in it, it will run but have no effect
func (tn *TrieNode) Insert(word string) {

	word = strings.ToLower(word)
	root := tn
	for i := 0; i < len(word); i++ {

		if root.children[word[i]] == nil {
			newTn := NewTrie()
			root.children[word[i]] = newTn
		}

		root = root.children[word[i]]
	}
	root.isLeaf = true
}

// returns if there's an exact match for the word given, case insensitive
func (tn *TrieNode) Search(word string) bool {

	root := tn
	word = strings.ToLower(word)

	for i := range word {
		if root.children[word[i]] == nil {
			return false
		}
		root = root.children[word[i]]
	}
	return root.isLeaf
}

// returns if there's 1 or more words starting with the given prefix
func (tn *TrieNode) SearchPrefix(word string) bool {

	root := tn
	word = strings.ToLower(word)

	for i := range word {
		if root.children[word[i]] == nil {
			return false
		}
		root = root.children[word[i]]
	}
	return true
}

// recursive step for GetWordsWithPrefix
// ASSUMES currentWord is already in tn, should not be used without checking
func (tn *TrieNode) recursiveGetWords(currentWord string, key byte) []string {

	var wordArray []string
	var newWord string = currentWord + string(key)

	if tn.isLeaf {
		for k, i := range tn.children {
			wordArray = append(wordArray, i.recursiveGetWords(newWord, k)...)
		}
		wordArray = append(wordArray, newWord)
		return wordArray
	}

	for k, i := range tn.children {
		wordArray = append(wordArray, i.recursiveGetWords(newWord, k)...)
	}
	return wordArray
}

// returns nil if no child word is found with the given prefix
func (tn *TrieNode) GetWordsWithPrefix(word string) []string {
	root := tn
	word = strings.ToLower(word)

	for i := range word {
		if root.children[word[i]] == nil {
			return nil
		}
		root = root.children[word[i]]
	}
	return root.recursiveGetWords(word, 0)
}

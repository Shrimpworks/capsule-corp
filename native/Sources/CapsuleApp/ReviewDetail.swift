import SwiftUI

struct ReviewDetail: View {
    let review: ReviewPresentation
    let model: DraftModel

    var body: some View {
        VStack(alignment: .leading) {
            Text(review.title).font(.title2.bold())
            Text(review.status)
            row("Source", review.source)
            row("Input", review.input)
            row("Limits", review.limits)
            row("Result", review.result)
            HStack {
                Button("Cancel draft") { model.review(review.id, action: .cancel) }
                    .accessibilityLabel("Cancel draft \(review.title)")
                    .onKeyPress(.return) { .handled }
                Button("Decline draft") { model.review(review.id, action: .decline) }
                    .accessibilityLabel("Decline draft \(review.title)")
                    .onKeyPress(.return) { .handled }
            }
            .disabled(!review.canReview)
            Text(review.availability)
        }
        .padding()
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private func row(_ label: String, _ value: String) -> some View {
        LabeledContent(label, value: value)
            .accessibilityElement(children: .combine)
            .accessibilityLabel("\(label), \(value)")
    }
}
